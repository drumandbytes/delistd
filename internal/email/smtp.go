// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package email

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"log"
	"mime"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"net/smtp"
	"net/textproto"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/oauth"
)

// Sender is the part of SMTPSender that callers (and their test stubs) need.
type Sender interface {
	Send(ctx context.Context, msg Message) Result
}

// SMTPSender sends mail through the configured account.
type SMTPSender struct {
	config config.SMTPConfig
	from   string
	// copySelf also delivers each message to its own From address (options.bcc_self).
	copySelf bool
}

// NewSMTPSender returns a sender for the account; from is kept for callers
// that want to show it.
func NewSMTPSender(cfg config.SMTPConfig, from string) *SMTPSender {
	return &SMTPSender{config: cfg, from: from}
}

// SenderFor returns the sender for real letters from ec: options.bcc_self
// applies. Setup tests use NewSMTPSender and are never copied.
func SenderFor(cfg *config.Config, ec config.EmailConfig) *SMTPSender {
	s := NewSMTPSender(ec.SMTP, ec.From)
	s.copySelf = cfg.Options.BCCSelf
	return s
}

// Send delivers msg and reports the Message-ID it went out under.
func (s *SMTPSender) Send(ctx context.Context, msg Message) Result {
	fail := func(err error) Result { return Result{Success: false, Error: err} }
	if err := validateMessage(msg); err != nil {
		return fail(err)
	}
	// "Name <addr>" is a fine From but not a valid MAIL FROM path: the
	// envelope gets the bare address, the From header the encoded name.
	from, _ := mail.ParseAddress(msg.From)
	to, _ := mail.ParseAddress(msg.To)
	msg.From, msg.To = from.String(), to.String()
	if strings.ContainsAny(msg.Subject, "\r\n") { // header injection
		return fail(fmt.Errorf("subject contains invalid characters"))
	}

	auth, err := s.authenticator(ctx)
	if err != nil {
		return fail(err)
	}
	if auth == nil && s.config.Username != "" {
		return fail(errors.New(authNeedsTLSText))
	}

	// our own Message-ID, so the one recorded in history is the one the
	// broker receives and quotes back in In-Reply-To
	domain := from.Address[strings.LastIndex(from.Address, "@")+1:]
	messageID := "<" + rand.Text() + "@" + domain + ">"

	raw := []byte(formatMessage(msg, messageID, time.Now()))
	var copyTo string
	if s.copySelf && !strings.EqualFold(from.Address, to.Address) {
		copyTo = from.Address
	}
	err = s.transact(ctx, auth, from.Address, to.Address, copyTo, raw, s.config.TLS())
	if errors.Is(err, errCopyDropped) { // nothing was handed over yet, so sending again is safe
		err = s.transact(ctx, auth, from.Address, to.Address, "", raw, s.config.TLS())
	}
	if err != nil {
		if errors.Is(err, errNoReply) {
			return Result{Uncertain: true, MessageID: messageID, Error: errors.New(noReplyText)}
		}
		return fail(sanitizeSMTPError(err, s.config.Host))
	}
	return Result{Success: true, MessageID: messageID}
}

// authenticator is the login for the configured account: a password or an
// OAuth token. It is nil when the connection is not TLS, since credentials
// must never cross in plaintext.
func (s *SMTPSender) authenticator(ctx context.Context) (smtp.Auth, error) {
	if !s.config.TLS() {
		return nil, nil
	}
	secret, err := config.Reveal(s.config.Password)
	if err != nil {
		return nil, err
	}
	if s.config.Auth != config.AuthOAuth2 {
		return smtp.PlainAuth("", s.config.Username, secret, s.config.Host), nil
	}
	token, err := oauth.AccessFor(ctx, config.OAuthClientID(s.config.ClientID), secret)
	if err != nil {
		return nil, err
	}
	return oauth.SMTPAuth(s.config.Username, token), nil
}

var msgIDRe = regexp.MustCompile(`^<[^<>\s]{1,250}>$`)

// formatMessage builds the RFC 5322 message. A non-ASCII subject is encoded
// as an RFC 2047 word, and a body that is not plain 7-bit text (accented
// names, very long lines) is sent quoted-printable, so no server on the way
// has to support 8-bit mail. Date is required by the RFC and its absence
// counts against a message in spam scoring.
func formatMessage(msg Message, messageID string, now time.Time) string {
	var b strings.Builder
	header := func(name, value string) { b.WriteString(name + ": " + value + "\r\n") }
	header("Message-ID", messageID)
	header("Date", now.Format(time.RFC1123Z))
	header("From", msg.From)
	header("To", msg.To)
	header("Subject", mime.QEncoding.Encode("utf-8", msg.Subject))
	var refs []string
	for _, id := range msg.References {
		// they come from received mail, so only a well-formed one goes into a header
		if msgIDRe.MatchString(id) {
			refs = append(refs, id)
		}
	}
	if len(refs) > 0 {
		header("In-Reply-To", refs[len(refs)-1])
		header("References", strings.Join(refs, "\r\n "))
	}
	header("MIME-Version", "1.0")
	header("Content-Type", "text/plain; charset=utf-8")
	if plainEnough(msg.Body) {
		header("Content-Transfer-Encoding", "7bit")
		b.WriteString("\r\n" + msg.Body)
		return b.String()
	}
	header("Content-Transfer-Encoding", "quoted-printable")
	b.WriteString("\r\n")
	w := quotedprintable.NewWriter(&b)
	_, _ = w.Write([]byte(msg.Body))
	_ = w.Close()
	return b.String()
}

// plainEnough reports whether text can go out as 7bit: ASCII only, lines no
// longer than the 998 octets RFC 5322 allows.
func plainEnough(text string) bool {
	line := 0
	for i := 0; i < len(text); i++ {
		c := text[i]
		if c >= 0x80 || c == 0 {
			return false
		}
		if c == '\n' {
			line = 0
			continue
		}
		if line++; line > 998 {
			return false
		}
	}
	return true
}

// Texts the stored error of an auth problem is reduced to; Batch counts them.
const (
	authFailedText   = "SMTP authentication failed"
	authNeedsTLSText = "SMTP auth requires TLS"
)

// errNoReply marks a letter that was handed over in full with no reply to say
// whether the server took it (RFC 1047). It must not be retried on its own.
var errNoReply = errors.New("no reply after the message")

const noReplyText = "no reply from the SMTP server after the message: check your Sent folder"

// errCopyDropped: the server ended the session over the copy to the user's own
// address, before the letter was handed over.
var errCopyDropped = errors.New("connection lost at the copy")

// errAuth marks a failure of the AUTH step. Auth failures are classified by
// step and reply code, not by text: a broker's "550 not authorized" at RCPT
// is not a login problem, and Batch stops after MaxAuthFailures of them.
var errAuth = errors.New("authentication failed")

// isAuthFailure: the AUTH step failed, or a later step got 530 (authentication
// required) or 535 (credentials invalid), the codes RFC 4954 reserves for it.
func isAuthFailure(err error) bool {
	var tp *textproto.Error
	return errors.Is(err, errAuth) || errors.As(err, &tp) && (tp.Code == 530 || tp.Code == 535)
}

// stepError is a failure of one SMTP command, remembering which.
type stepError struct {
	what      string
	err       error
	recipient bool // the RCPT TO step
}

func (e *stepError) Error() string { return e.what + ": " + e.err.Error() }
func (e *stepError) Unwrap() error { return e.err }

// smtpErrors turns a low-level error into a message that is safe to store and
// show: no server banners, hostnames or credentials. The first matching
// fragment wins.
var smtpErrors = []struct {
	fragments []string
	message   string
}{
	{[]string{"certificate"}, "TLS certificate error"},
	// "actively refused" is how Windows words a refused connection.
	{[]string{"connection refused", "actively refused"}, "could not connect to the SMTP server (wrong host/port, or a local bridge like Proton Mail Bridge isn't running)"},
	{[]string{"starttls"}, "SMTP server does not support STARTTLS on this port"},
}

// rateLimitFragments are how providers word a sending cap or throttle: Gmail
// "5.4.5 Daily user sending limit exceeded", Amazon SES "Maximum sending rate
// exceeded" / "Daily message quota exceeded", Microsoft "message rate limit
// exceeded", 454 "Too many login attempts".
var rateLimitFragments = []string{
	"sending limit", "5.4.5", "limit exceeded", "exceeded the limit", "quota exceeded",
	"sending rate", "rate limit", "throttl", "too many messages", "too many emails",
	"too many login attempts",
	// Proton's help page names its limits "Hourly external limit reached",
	// "Daily external BCC sending limit reached" and so on; Bridge relays the
	// API's text. UNVERIFIED: no real Bridge reply has been captured, these
	// come from the help page only.
	"external limit reached", "bcc sending limit reached",
}

// rateLimitError says a cap was hit, not that the settings are wrong. host is
// the SMTP host: a known preset is named, a custom server stays generic.
func rateLimitError(host string) error {
	name := "The SMTP server"
	switch {
	case strings.EqualFold(host, config.OutlookOAuth.SMTPHost):
		name = "Outlook.com" // not in Providers: the web forms add it
	case host != "" && config.ProviderIDForHosts(host, "") != "custom":
		name = config.ProviderName(host)
	}
	return fmt.Errorf("%s says the sending limit was reached (hourly or daily cap, or too many attempts), not that the settings are wrong; caps usually reset within an hour or a day, or send from another account", name)
}

func sanitizeSMTPError(err error, host string) error {
	if isAuthFailure(err) {
		return errors.New(authFailedText)
	}
	text := strings.ToLower(err.Error())
	for _, rule := range smtpErrors {
		for _, f := range rule.fragments {
			if strings.Contains(text, f) {
				return errors.New(rule.message)
			}
		}
	}
	for _, f := range rateLimitFragments {
		if strings.Contains(text, f) {
			return rateLimitError(host)
		}
	}
	// the server's own refusal of the recipient is the broker's answer, not a
	// settings problem; the code is safe to keep, the text may not be
	var se *stepError
	var tp *textproto.Error
	if errors.As(err, &se) && se.recipient && errors.As(err, &tp) && tp.Code >= 500 {
		return fmt.Errorf("recipient rejected by server (%d)", tp.Code)
	}
	return errors.New("SMTP error: check your configuration")
}

func (s *SMTPSender) address() string {
	return net.JoinHostPort(s.config.Host, strconv.Itoa(s.config.Port))
}

// connect dials the server and secures the connection: TLS from the first byte
// on port 465, mandatory STARTTLS elsewhere, never opportunistic, because the
// login must not cross in plaintext. net/smtp ignores contexts, so a silent
// server would hang forever; closing the connection when ctx ends unblocks its
// reads and writes. Call stop when finished.
func (s *SMTPSender) connect(ctx context.Context, useTLS bool) (*smtp.Client, func(), error) {
	var dialer net.Dialer
	conn, err := dialer.DialContext(ctx, "tcp", s.address())
	if err != nil {
		return nil, nil, fmt.Errorf("connection failed: %w", err)
	}
	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
	}
	finished := make(chan struct{})
	go func() {
		select {
		case <-ctx.Done():
			_ = conn.Close()
		case <-finished:
		}
	}()
	stop := func() { close(finished) }
	abort := func(c io.Closer, err error) (*smtp.Client, func(), error) {
		_ = c.Close()
		stop()
		return nil, nil, err
	}

	wire := net.Conn(conn)
	implicitTLS := useTLS && config.ImplicitTLS(s.config.Port)
	if implicitTLS {
		secured := tls.Client(conn, config.TLSFor(s.config.Host))
		if err := secured.HandshakeContext(ctx); err != nil {
			return abort(conn, fmt.Errorf("TLS handshake failed: %w", err))
		}
		wire = secured
	}
	client, err := smtp.NewClient(wire, s.config.Host)
	if err != nil {
		return abort(wire, fmt.Errorf("SMTP client creation failed: %w", err))
	}
	if useTLS && !implicitTLS {
		if ok, _ := client.Extension("STARTTLS"); !ok {
			return abort(client, fmt.Errorf("server does not offer STARTTLS on port %d", s.config.Port))
		}
		if err := client.StartTLS(config.TLSFor(s.config.Host)); err != nil {
			return abort(client, fmt.Errorf("STARTTLS failed: %w", err))
		}
	}
	return client, stop, nil
}

// VerifyLogin connects and authenticates without sending anything, so setup can
// tell a bad login from a working one. The error keeps the server's own words
// (Send's is sanitized) because it is shown to the person who just set the
// account up.
func (s *SMTPSender) VerifyLogin(ctx context.Context) error {
	if !s.config.TLS() {
		return errors.New("SMTP login needs TLS")
	}
	auth, err := s.authenticator(ctx)
	if err != nil {
		return err
	}
	client, stop, err := s.connect(ctx, true)
	if err != nil {
		return err
	}
	defer stop()
	defer func() { _ = client.Close() }()
	if err := client.Auth(auth); err != nil {
		return err
	}
	return client.Quit()
}

// transact runs one SMTP transaction under ctx: login if auth is set, then
// MAIL FROM, RCPT TO and DATA. copyTo, if set, is a second envelope recipient
// that no header names; the letter goes out even if the server refuses it.
func (s *SMTPSender) transact(ctx context.Context, auth smtp.Auth, from, to, copyTo string, data []byte, useTLS bool) error {
	client, stop, err := s.connect(ctx, useTLS)
	if err != nil {
		return err
	}
	defer stop()
	defer func() { _ = client.Close() }()

	if auth != nil {
		if err := client.Auth(auth); err != nil {
			return fmt.Errorf("%w: %w", errAuth, err)
		}
	}
	if err := client.Mail(from); err != nil {
		return &stepError{what: "sender rejected", err: err}
	}
	if err := client.Rcpt(to); err != nil {
		return &stepError{what: "recipient rejected", err: err, recipient: true}
	}
	if copyTo != "" {
		if err := client.Rcpt(copyTo); err != nil {
			code, dropped := "no reply code", true
			var tp *textproto.Error
			if errors.As(err, &tp) {
				code, dropped = strconv.Itoa(tp.Code), tp.Code == 421 // 421: the server is closing the connection
			}
			log.Printf("Warning: the mail server refused the copy to your own address (%s); sending the letter without it", code)
			if dropped {
				return errCopyDropped
			}
		}
	}

	w, err := client.Data()
	if err != nil {
		return fmt.Errorf("data command failed: %w", err)
	}
	if _, err := w.Write(data); err != nil {
		return fmt.Errorf("message write failed: %w", err)
	}
	if err := w.Close(); err != nil {
		// a 4xx or 5xx is a definite no; anything else is a lost reply
		var tp *textproto.Error
		if !errors.As(err, &tp) {
			return fmt.Errorf("%w: %w", errNoReply, err)
		}
		return fmt.Errorf("message finalization failed: %w", err)
	}
	// The server accepted the mail at Close; a failed QUIT must not turn that
	// into a failed send, or the broker is mailed again.
	_ = client.Quit()
	return nil
}
