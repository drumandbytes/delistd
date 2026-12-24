// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

// Package imaptest runs go-imap's in-memory server for tests: STARTTLS on
// loopback (config.TLSFor skips verification there), any login name with
// password "password".
package imaptest

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/emersion/go-imap"
	"github.com/emersion/go-imap/backend"
	"github.com/emersion/go-imap/backend/memory"
	"github.com/emersion/go-imap/server"

	"github.com/drumandbytes/delistd/internal/config"
)

type Server struct {
	// Inbox connects to this server's INBOX, archiving to "Delistd". Its
	// AuthServerID is mx.example: DeliverWithHeaders callers use that id.
	Inbox    config.InboxConfig
	backend  *memory.Backend
	searches atomic.Int32
}

// Options picks the extensions the test server offers.
type Options struct {
	Move    bool // MOVE (RFC 6851)
	UIDPlus bool // UIDPLUS (RFC 4315): UID EXPUNGE
}

// StartWith serves an empty INBOX (plus the memory backend's one sample message) with the extensions o asks for.
func StartWith(t testing.TB, o Options) *Server {
	t.Helper()
	move := o.Move
	s := &Server{backend: memory.New()}
	ts := httptest.NewTLSServer(http.NotFoundHandler())
	t.Cleanup(ts.Close)

	srv := server.New(&wrapper{Backend: s.backend, move: move, searches: &s.searches})
	if o.UIDPlus {
		srv.Enable(uidplusExt{})
	}
	srv.TLSConfig = ts.TLS.Clone()
	srv.ErrorLog = log.New(io.Discard, "", 0)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	tl := &trackedListener{Listener: ln}
	served := make(chan struct{})
	go func() { defer close(served); _ = srv.Serve(tl) }()
	// go-imap's Server.Close races with a connection still finishing STARTTLS,
	// so drop the sockets and let every connection goroutine end before it.
	t.Cleanup(func() {
		_ = ln.Close()
		<-served
		for _, c := range tl.conns {
			_ = c.Conn.Close()
		}
		tl.open.Wait()
		_ = srv.Close()
	})

	s.Inbox = config.InboxConfig{Enabled: true, Server: "127.0.0.1", Port: ln.Addr().(*net.TCPAddr).Port,
		Email: "username", Password: "password", Folder: "INBOX", ArchiveFolder: "Delistd",
		AuthServerID: "mx.example"} // loopback has no domain of its own; tests stamp their Authentication-Results with this id
	return s
}

// trackedListener remembers accepted connections and counts those the server
// has not closed yet. conns is only safe to read once Serve has returned.
type trackedListener struct {
	net.Listener
	conns []*trackedConn
	open  sync.WaitGroup
}

func (l *trackedListener) Accept() (net.Conn, error) {
	c, err := l.Listener.Accept()
	if err != nil {
		return nil, err
	}
	l.open.Add(1)
	tc := &trackedConn{Conn: c, closed: sync.OnceFunc(l.open.Done)}
	l.conns = append(l.conns, tc)
	return tc, nil
}

type trackedConn struct {
	net.Conn
	closed func()
}

// Close is what the server calls, last thing before it forgets the connection.
func (c *trackedConn) Close() error {
	defer c.closed()
	return c.Conn.Close()
}

// Mailbox returns the named mailbox, creating it if needed.
func (s *Server) Mailbox(t testing.TB, name string) *memory.Mailbox {
	t.Helper()
	u, err := s.backend.Login(nil, "username", "password")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := u.GetMailbox(name); err != nil {
		if err := u.CreateMailbox(name); err != nil {
			t.Fatal(err)
		}
	}
	mb, err := u.GetMailbox(name)
	if err != nil {
		t.Fatal(err)
	}
	return mb.(*memory.Mailbox)
}

// Deliver puts a plain-text message dated now into folder.
func (s *Server) Deliver(t testing.TB, folder, from, subject, body string) {
	t.Helper()
	s.DeliverAt(t, folder, from, subject, body, time.Now())
}

// DeliverAt is Deliver with a given Date header.
func (s *Server) DeliverAt(t testing.TB, folder, from, subject, body string, date time.Time) {
	t.Helper()
	s.DeliverWithHeaders(t, folder, from, subject, body, date)
}

// DeliverWithHeaders is DeliverAt plus extra raw header lines, e.g.
// "Authentication-Results: mx.example; dmarc=pass".
func (s *Server) DeliverWithHeaders(t testing.TB, folder, from, subject, body string, date time.Time, headers ...string) {
	t.Helper()
	extra := ""
	for _, h := range headers {
		extra += h + "\r\n"
	}
	msg := extra + fmt.Sprintf("From: %s\r\nTo: username@example.com\r\nSubject: %s\r\nDate: %s\r\nMessage-ID: <%d@test>\r\nContent-Type: text/plain\r\n\r\n%s",
		from, subject, date.Format(time.RFC1123Z), time.Now().UnixNano(), body)
	if err := s.Mailbox(t, folder).CreateMessage(nil, time.Now(), strings.NewReader(msg)); err != nil {
		t.Fatal(err)
	}
}

// MailboxNames lists every mailbox.
func (s *Server) MailboxNames(t testing.TB) []string {
	t.Helper()
	u, err := s.backend.Login(nil, "username", "password")
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := u.ListMailboxes(false)
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, len(boxes))
	for i, b := range boxes {
		names[i] = b.Name()
	}
	return names
}

func (s *Server) Count(t testing.TB, folder string) int {
	t.Helper()
	return len(s.Mailbox(t, folder).Messages)
}

// Searches is how many UID SEARCH commands the server has served: one per
// fetch pass over a folder, so a test can count mailbox scans.
func (s *Server) Searches() int { return int(s.searches.Load()) }

// wrapper lets any login name in (so two profiles' inboxes can differ),
// counts searches and optionally adds MOVE.
type wrapper struct {
	*memory.Backend
	move     bool
	searches *atomic.Int32
}

func (b *wrapper) Login(ci *imap.ConnInfo, _, pass string) (backend.User, error) {
	u, err := b.Backend.Login(ci, "username", pass)
	if err != nil {
		return u, err
	}
	return countUser{u, b.move, b.searches}, nil
}

type countUser struct {
	backend.User
	move     bool
	searches *atomic.Int32
}

func (u countUser) GetMailbox(name string) (backend.Mailbox, error) {
	mb, err := u.User.GetMailbox(name)
	if err != nil {
		return nil, err
	}
	c := countMailbox{mb, u.searches}
	if u.move {
		return moveMailbox{c}, nil
	}
	return c, nil
}

type countMailbox struct {
	backend.Mailbox
	searches *atomic.Int32
}

func (m countMailbox) SearchMessages(uid bool, c *imap.SearchCriteria) ([]uint32, error) {
	m.searches.Add(1)
	return m.Mailbox.SearchMessages(uid, c)
}

func (m countMailbox) Unwrap() backend.Mailbox { return m.Mailbox }

type moveMailbox struct{ backend.Mailbox }

func (m moveMailbox) Unwrap() backend.Mailbox { return m.Mailbox }

// MoveMessages copies and then removes only the named messages; Expunge would
// also drop every other \Deleted message in the folder, which real MOVE leaves.
func (m moveMailbox) MoveMessages(uid bool, seq *imap.SeqSet, dest string) error {
	if err := m.CopyMessages(uid, seq, dest); err != nil {
		return err
	}
	var mbx backend.Mailbox = m
	for {
		u, ok := mbx.(interface{ Unwrap() backend.Mailbox })
		if !ok {
			break
		}
		mbx = u.Unwrap()
	}
	mb, ok := mbx.(*memory.Mailbox)
	if !ok {
		return errors.New("moveMailbox: not a memory mailbox")
	}
	var kept []*memory.Message
	for i, msg := range mb.Messages {
		n := uint32(i + 1)
		if uid {
			n = msg.Uid
		}
		if !seq.Contains(n) {
			kept = append(kept, msg)
		}
	}
	mb.Messages = kept
	return nil
}
