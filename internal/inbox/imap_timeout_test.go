// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package inbox

import (
	"bufio"
	"context"
	"crypto/tls"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/emersion/go-imap"

	"github.com/drumandbytes/delistd/internal/config"
)

// loginServer greets, accepts LOGIN and SELECT, and hands every other command
// to onCmd; the server goes quiet or slow there, after login.
func loginServer(t *testing.T, onCmd func(conn net.Conn, tag, cmd string) error) config.InboxConfig {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewTLSServer(http.NotFoundHandler()) // only for its self-signed certificate
	t.Cleanup(func() { _ = ln.Close(); ts.Close() })
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		br := bufio.NewReader(conn)
		if writeLines(conn, "* OK [CAPABILITY IMAP4rev1 STARTTLS] ready") != nil {
			return
		}
		for {
			tag, rest, err := readCommandLine(br)
			if err != nil {
				return // the client hung up
			}
			switch cmd := strings.ToUpper(rest); {
			case cmd == "STARTTLS":
				if writeLines(conn, tag+" OK begin TLS") != nil {
					return
				}
				conn = tls.Server(conn, ts.TLS.Clone())
				br = bufio.NewReader(conn)
				continue
			case cmd == "CAPABILITY":
				err = writeLines(conn, "* CAPABILITY IMAP4rev1 IDLE", tag+" OK")
			case strings.HasPrefix(cmd, "LOGIN"):
				err = writeLines(conn, tag+" OK LOGIN completed")
			case strings.HasPrefix(cmd, "SELECT"):
				err = writeLines(conn, "* 1 EXISTS", "* FLAGS ()", tag+" OK [READ-WRITE] SELECT completed")
			default:
				err = onCmd(conn, tag, cmd)
			}
			if err != nil {
				return
			}
		}
	}()
	port := ln.Addr().(*net.TCPAddr).Port
	return config.InboxConfig{Server: "127.0.0.1", Port: port, Email: "u", Password: "p", Folder: "INBOX"}
}

func shrinkTimeouts(t *testing.T, dial, command, fetch time.Duration) {
	od, oc, of := dialTimeout, commandTimeout, fetchTimeout
	dialTimeout, commandTimeout, fetchTimeout = dial, command, fetch
	t.Cleanup(func() { dialTimeout, commandTimeout, fetchTimeout = od, oc, of })
}

// A server that logs in and then never answers must not hang a command, with
// or without a context deadline.
func TestCommandTimesOutOnServerSilentAfterLogin(t *testing.T) {
	shrinkTimeouts(t, time.Second, 300*time.Millisecond, time.Second)
	cfg := loginServer(t, func(net.Conn, string, string) error { time.Sleep(time.Hour); return nil })
	m := NewMonitor(cfg, nil)
	if err := m.Connect(context.Background()); err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	if _, err := m.FetchBrokerEmails(context.Background(), 1); err == nil {
		t.Fatal("expected an error from a server that stopped answering")
	}
	if d := time.Since(start); d > 3*time.Second {
		t.Fatalf("took %v", d)
	}
}

// ctx ending after Connect returned must still close the connection under a
// command that has no timeout left to give.
func TestContextEndStopsCommandAfterConnect(t *testing.T) {
	shrinkTimeouts(t, time.Minute, time.Minute, time.Minute)
	cfg := loginServer(t, func(net.Conn, string, string) error { time.Sleep(time.Hour); return nil })
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	m := NewMonitor(cfg, nil)
	if err := m.Connect(ctx); err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	if _, err := m.FetchBrokerEmails(ctx, 1); err == nil {
		t.Fatal("expected an error")
	}
	if d := time.Since(start); d > 3*time.Second {
		t.Fatalf("took %v", d)
	}
	done := make(chan struct{})
	go func() { _ = m.Disconnect(); close(done) }()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("Disconnect hung on the dead connection")
	}
}

// A FETCH that streams for longer than commandTimeout still completes: it
// runs under fetchTimeout.
func TestSlowFetchOutlivesCommandTimeout(t *testing.T) {
	shrinkTimeouts(t, time.Second, 200*time.Millisecond, 5*time.Second)
	cfg := loginServer(t, func(conn net.Conn, tag, cmd string) error {
		if strings.HasPrefix(cmd, "UID FETCH") {
			time.Sleep(600 * time.Millisecond)
			return writeLines(conn, tag+" OK FETCH completed")
		}
		return writeLines(conn, tag+" OK")
	})
	m := NewMonitor(cfg, nil)
	if err := m.Connect(context.Background()); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = m.Disconnect() }()
	if _, err := m.client.Select("INBOX", false); err != nil {
		t.Fatal(err)
	}
	set := new(imap.SeqSet)
	set.AddNum(1)
	if _, err := m.fetchMessagesCtx(context.Background(), set, []imap.FetchItem{imap.FetchUid}, &imap.BodySectionName{Peek: true}, 1); err != nil {
		t.Fatalf("slow FETCH failed: %v", err)
	}
	if m.client.Timeout != commandTimeout {
		t.Errorf("Timeout left at %v after the fetch", m.client.Timeout)
	}
}

// With no context deadline at all, dialTimeout alone must end Connect.
func TestConnectGivesUpOnSilentServerWithoutContextDeadline(t *testing.T) {
	shrinkTimeouts(t, 300*time.Millisecond, 300*time.Millisecond, time.Second)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ln.Close() }()
	go func() {
		c, err := ln.Accept()
		if err == nil {
			defer func() { _ = c.Close() }()
			time.Sleep(5 * time.Second)
		}
	}()
	m := NewMonitor(config.InboxConfig{Server: "127.0.0.1", Port: ln.Addr().(*net.TCPAddr).Port, Email: "u", Password: "p"}, nil)
	start := time.Now()
	if err := m.Connect(context.Background()); err == nil {
		t.Fatal("expected an error from a silent server")
	}
	if d := time.Since(start); d > 3*time.Second {
		t.Fatalf("Connect took %v", d)
	}
}
