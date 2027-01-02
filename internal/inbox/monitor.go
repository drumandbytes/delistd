// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package inbox

import (
	"context"
	"crypto/tls"
	"fmt"
	"log"
	"net"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/history"
	"github.com/drumandbytes/delistd/internal/oauth"
	"github.com/emersion/go-imap/client"
	"golang.org/x/net/publicsuffix"
)

// Monitor reads the inbox over IMAP and recognises mail from known brokers.
type Monitor struct {
	config  config.InboxConfig
	client  *client.Client
	brokers map[string]broker.Broker         // by the domain mail comes from; by full address for a free-mail broker
	stop    func() bool                      // cancels the ctx watcher that closes the connection; see Connect
	own     map[string]bool                  // the user's own addresses, see NewMonitor
	threads map[string]history.MessageBroker // known Message-ID -> broker, see LoadThreads
}

// freeMail domains host unrelated senders, so a broker on one (a gmail.com
// privacy address) owns its address, never the domain.
var freeMail = map[string]bool{
	"gmail.com": true, "googlemail.com": true, "yahoo.com": true, "ymail.com": true,
	"outlook.com": true, "hotmail.com": true, "live.com": true, "msn.com": true,
	"aol.com": true, "icloud.com": true, "me.com": true, "mac.com": true,
	"protonmail.com": true, "proton.me": true, "gmx.com": true, "gmx.net": true,
	"mail.com": true, "zoho.com": true, "yandex.com": true,
}

// IsFreeMail reports whether domain is a public mailbox provider, whose
// addresses say nothing about who owns them.
func IsFreeMail(domain string) bool { return freeMail[strings.ToLower(domain)] }

// brokerFor finds the broker a sender belongs to.
func (m *Monitor) brokerFor(from, domain string) (broker.Broker, bool) {
	if domain == "" {
		return broker.Broker{}, false
	}
	if freeMail[domain] {
		b, ok := m.brokers[strings.ToLower(from)]
		return b, ok
	}
	if b, ok := m.brokers[domain]; ok {
		return b, true
	}
	// A subdomain of a broker's own domain (mg.mailer.intelius.com for
	// intelius.com) is the broker's mail system. The nearest indexed parent
	// wins, and the walk stops at the registrable domain so a public suffix is
	// never a parent.
	root, err := publicsuffix.EffectiveTLDPlusOne(domain)
	if err != nil {
		return broker.Broker{}, false
	}
	for p := domain; p != root; {
		_, p, _ = strings.Cut(p, ".")
		if isSharedPlatform(p) {
			return broker.Broker{}, false
		}
		if b, ok := m.brokers[p]; ok {
			return b, true
		}
	}
	return broker.Broker{}, false
}

// genericPlatforms host mail for many unrelated senders, and with
// privacyPlatforms make up the shared platforms: a broker indexed on one
// (hubspot-inc owns hubspot.com) owns that domain only, never its subdomains,
// which customers send from.
var genericPlatforms = []string{
	"hubspot.com", "salesforce.com", "force.com", "mailgun.org", "sendgrid.net", "amazonses.com",
	"amazonaws.com", "google.com", "microsoft.com", "office365.com", "intercom.io", "helpscout.net",
}

func isSharedPlatform(host string) bool {
	return slices.ContainsFunc(privacyPlatforms, func(p string) bool { return hostIs(host, p) }) ||
		slices.ContainsFunc(genericPlatforms, func(p string) bool { return hostIs(host, p) })
}

// LoadThreads reads the Message-IDs we sent, so mail from a sender that is not
// a broker's own domain (a helpdesk or privacy platform answering for it) is
// still attributed when it quotes one. A failure is logged and leaves the
// monitor domain-only.
func (m *Monitor) LoadThreads(store *history.Store) {
	threads, err := store.BrokersByMessageID()
	if err != nil {
		log.Printf("Warning: failed to load sent message ids, matching replies by sender domain only: %v", err)
		return
	}
	m.threads = threads
}

// threadBroker finds the broker of the request that e quotes in In-Reply-To
// or References. Only someone who saw our Message-ID can quote it.
func (m *Monitor) threadBroker(e *Email) (history.MessageBroker, bool) {
	for _, id := range append([]string{e.InReplyTo}, e.References...) {
		if b, ok := m.threads[history.NormalizeMessageID(id)]; ok {
			return b, true
		}
	}
	return history.MessageBroker{}, false
}

type Email struct {
	UID        uint32 // the IMAP UID, for moving or deleting it afterwards
	MessageID  string
	InReplyTo  string   // the Message-ID this mail answers
	References []string // Message-IDs of the thread so far
	// AuthResults is what the inbox server itself wrote in
	// Authentication-Results; empty when it adds none or its authserv-id is not
	// trusted (a sender can write one too). See receiverAuthResults and
	// Authenticated.
	AuthResults string
	// AuthHeld says why AuthResults is empty (history.Held*).
	AuthHeld string
	// QuotedIDs are Message-ID headers found in an attached original (bounces).
	QuotedIDs []string
	// failedRecipients are the addresses each recipient block of a bounce's
	// delivery-status part names.
	failedRecipients [][]string
	From             string
	FromName         string // the sender's display name, e.g. "Mail Delivery System"
	FromDomain       string
	Subject          string
	Body             string
	HTMLBody         string
	ReceivedAt       time.Time // the Date header: the sender sets it
	Arrived          time.Time // IMAP INTERNALDATE, set by the server; zero if not fetched
	BrokerID         string    // set when the sender is a known broker, or the mail quotes a request we sent
	BrokerName       string
	// ThreadMatched is set when the broker was found only through a quoted
	// Message-ID because the sender's domain is not the broker's (a helpdesk or
	// privacy platform answering for it).
	ThreadMatched bool
	// Own is set when the user's own address sent it, or it is a bounce of the
	// user's copy of a letter; BrokerID is then empty.
	Own bool
	// ManualMatch is set when a person attached the mail to its broker: they
	// read it, so the sender needs no further vouching.
	ManualMatch bool
}

// NewMonitor returns a monitor for one inbox. Mail from the inbox login or an
// address in own (config.OwnAddresses) is the user's: a copy of a letter, say.
// It is never taken for a reply, even when the user's domain is a broker's.
func NewMonitor(cfg config.InboxConfig, brokerList []broker.Broker, own ...string) *Monitor {
	byDomain := map[string]broker.Broker{}
	for _, b := range brokerList {
		if _, host, ok := strings.Cut(b.Email, "@"); ok && !strings.Contains(host, "@") {
			if host = strings.ToLower(host); freeMail[host] {
				byDomain[strings.ToLower(strings.TrimSpace(b.Email))] = b
			} else {
				byDomain[host] = b
			}
		}
		if d := b.Domain(); d != "" {
			byDomain[d] = b // the website's domain wins over the mail domain when they are the same
		}
	}
	mine := map[string]bool{strings.ToLower(cfg.Email): true}
	for _, a := range own {
		mine[strings.ToLower(a)] = true
	}
	return &Monitor{config: cfg, brokers: byDomain, own: mine}
}

// Variables so tests can shrink them. go-imap v1 turns Timeout into one
// absolute deadline when a command starts, so it bounds the whole command, a
// streaming FETCH included.
var (
	dialTimeout    = 30 * time.Second // connect, TLS handshake and greeting
	commandTimeout = 60 * time.Second // each IMAP command; Watch lifts it for IDLE
	fetchTimeout   = 5 * time.Minute  // one FETCH batch: bodies of up to 10 messages
)

// Connect opens the connection and logs in, with a password or OAuth. A
// silent server cannot hold it past dialTimeout/commandTimeout, and ctx
// ending closes the connection, for as long as the Monitor is connected
// (Disconnect stops the watcher).
func (m *Monitor) Connect(ctx context.Context) error {
	addr := net.JoinHostPort(m.config.Server, strconv.Itoa(m.config.Port))
	log.Printf("Connecting to IMAP server %s...", addr)
	c, err := dialIMAP(ctx, addr, m.config.Server, m.config.Port)
	if err != nil {
		return err
	}
	stop := context.AfterFunc(ctx, func() { _ = c.Terminate() })
	c.Timeout = commandTimeout
	log.Printf("Connected, logging in as %s...", m.config.Email)

	if err := m.login(ctx, c); err != nil {
		stop()
		_ = c.Terminate()
		return err
	}
	if ctx.Err() != nil { // ctx ended during login: the connection is already closed
		stop()
		_ = c.Terminate()
		return ctx.Err()
	}
	m.client, m.stop = c, stop
	log.Printf("Login successful")
	return nil
}

func (m *Monitor) login(ctx context.Context, c *client.Client) error {
	secret, err := config.Reveal(m.config.Password)
	if err != nil {
		return err
	}
	if m.config.Auth != config.AuthOAuth2 {
		if err := c.Login(m.config.Email, secret); err != nil {
			return fmt.Errorf("failed to login: %w", err)
		}
		return nil
	}
	token, err := oauth.AccessFor(ctx, config.OAuthClientID(m.config.ClientID), secret)
	if err != nil {
		return err
	}
	if err := c.Authenticate(oauth.SASL{User: m.config.Email, Token: token}); err != nil {
		return fmt.Errorf("failed to login with OAuth: %w", err)
	}
	return nil
}

// dialIMAP uses TLS from the first byte on the implicit-TLS port and STARTTLS
// on any other, and never falls back to plaintext: LOGIN sends the password.
func dialIMAP(ctx context.Context, addr, host string, port int) (*client.Client, error) {
	dctx, cancel := context.WithTimeout(ctx, dialTimeout)
	defer cancel()
	conn, err := (&net.Dialer{}).DialContext(dctx, "tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to IMAP server: %w", err)
	}
	// the greeting is read inside client.New, which has no Timeout yet
	_ = conn.SetDeadline(time.Now().Add(dialTimeout))
	tlsCfg := config.TLSFor(host)
	implicit := config.ImplicitTLS(port)
	if implicit {
		tc := tls.Client(conn, tlsCfg)
		if err := tc.HandshakeContext(dctx); err != nil {
			_ = conn.Close()
			return nil, fmt.Errorf("failed to connect to IMAP server: %w", err)
		}
		conn = tc
	}
	stop := context.AfterFunc(dctx, func() { _ = conn.Close() })
	c, err := client.New(conn)
	if !stop() || err != nil {
		_ = conn.Close()
		if err == nil {
			err = dctx.Err()
		}
		return nil, fmt.Errorf("failed to connect to IMAP server: %w", err)
	}
	if !implicit {
		c.Timeout = dialTimeout
		if ok, err := c.SupportStartTLS(); err != nil || !ok {
			_ = c.Terminate()
			return nil, fmt.Errorf("IMAP server on port %d does not offer STARTTLS", port)
		}
		if err := c.StartTLS(tlsCfg); err != nil {
			_ = c.Terminate()
			return nil, fmt.Errorf("IMAP STARTTLS failed: %w", err)
		}
	}
	_ = conn.SetDeadline(time.Time{})
	return c, nil
}

func (m *Monitor) Disconnect() error {
	if m.client == nil {
		return nil
	}
	if m.stop != nil {
		m.stop()
	}
	return m.client.Logout()
}

var errNotConnected = fmt.Errorf("not connected to IMAP server")
