// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package email

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/textproto"
	"strconv"
	"strings"
	"testing"

	"github.com/drumandbytes/delistd/internal/config"
)

// Raw SMTP errors can echo credentials or server internals; the user gets
// a short category instead.
func TestSanitizeSMTPError(t *testing.T) {
	for raw, want := range map[string]string{
		"550 5.7.1 Relaying not authorized":           "check your configuration",
		"x509: certificate signed by unknown":         "TLS certificate error",
		"dial tcp 127.0.0.1:1025: connection refused": "could not connect",
		"server does not offer STARTTLS on port 25":   "does not support STARTTLS",
		"451 temporary local problem":                 "check your configuration",
	} {
		if got := sanitizeSMTPError(errors.New(raw), "smtp.gmail.com").Error(); !strings.Contains(got, want) {
			t.Errorf("%q -> %q, want %q", raw, got, want)
		}
	}
}

// Only a failure of the AUTH step itself is an auth failure.
func TestSanitizeSMTPErrorAuthByStep(t *testing.T) {
	err := fmt.Errorf("%w: %w", errAuth, errors.New("535 5.7.8 Bad credentials"))
	if got := sanitizeSMTPError(err, "smtp.gmail.com").Error(); got != "SMTP authentication failed" {
		t.Errorf("AUTH step failure -> %q", got)
	}
	locked := fmt.Errorf("sender rejected: %w", &textproto.Error{Code: 535, Msg: "5.7.8 locked"})
	if got := sanitizeSMTPError(locked, "smtp.gmail.com").Error(); got != "SMTP authentication failed" {
		t.Errorf("535 at MAIL -> %q", got)
	}
	notAuthorized := fmt.Errorf("recipient rejected: %w", &textproto.Error{Code: 550, Msg: "5.7.1 not authorized"})
	if got := sanitizeSMTPError(notAuthorized, "smtp.gmail.com").Error(); strings.Contains(got, "auth") {
		t.Errorf("550 not authorized at RCPT -> %q, want no auth wording", got)
	}
}

// A sending cap is not a settings problem, and the message names the preset
// provider; a custom server stays generic.
func TestSanitizeSMTPErrorRateLimit(t *testing.T) {
	for _, c := range []struct{ raw, host, want string }{
		{"550 5.4.5 Daily user sending limit exceeded", "smtp.gmail.com", "Gmail says"},
		{"454 4.7.0 Too many login attempts, try again", "smtp.gmail.com", "Gmail says"},
		{"554 5.2.0 Message rate limit exceeded", "smtp-mail.outlook.com", "Outlook.com says"},
		{"454 Throttling failure: Maximum sending rate exceeded", "email-smtp.eu-west-1.amazonaws.com", "Amazon SES (send only) says"},
		{"554 Daily message quota exceeded", "email-smtp.us-east-1.amazonaws.com", "Amazon SES (send only) says"},
		{"452 4.5.3 Too many emails per hour", "smtp.mail.me.com", "iCloud Mail says"},
		{"550 Daily sending limit exceeded", "127.0.0.1", "Proton Mail (Bridge) says"},
		{"552 5.2.3 Message quota exceeded", "mail.example.org", "The SMTP server says"},
	} {
		got := sanitizeSMTPError(errors.New(c.raw), c.host).Error()
		if !strings.Contains(got, c.want) || !strings.Contains(got, "sending limit was reached") {
			t.Errorf("%q @ %s -> %q, want %q", c.raw, c.host, got, c.want)
		}
		if strings.Contains(got, "check your configuration") || strings.Contains(got, c.raw) {
			t.Errorf("%q leaked or fell through: %q", c.raw, got)
		}
	}
}

func TestSendRejections(t *testing.T) {
	msg := Message{To: "privacy@acme.example", From: "jane@example.org", Subject: "x", Body: "hi"}

	crlf := msg
	crlf.Subject = "x\r\nBcc: victim@example.com"
	if res := NewSMTPSender(config.SMTPConfig{Host: "127.0.0.1", Port: 1}, msg.From).Send(context.Background(), crlf); res.Success {
		t.Error("CRLF in subject accepted")
	}

	noTLS := false
	plainAuth := NewSMTPSender(config.SMTPConfig{Host: "127.0.0.1", Port: 1, Username: "jane", UseTLS: &noTLS}, msg.From)
	if res := plainAuth.Send(context.Background(), msg); res.Success || !strings.Contains(res.Error.Error(), "requires TLS") {
		t.Errorf("plaintext auth: %+v", res)
	}

	refused := NewSMTPSender(config.SMTPConfig{Host: "127.0.0.1", Port: 1, UseTLS: &noTLS}, msg.From)
	if res := refused.Send(context.Background(), msg); res.Success || !strings.Contains(res.Error.Error(), "could not connect") {
		t.Errorf("refused: %+v", res)
	}
}

// fakeSMTP serves one connection that answers 554 to the command starting with
// step ("BODY" for the end of DATA) and 250 to the rest, and returns its port.
func fakeSMTP(t *testing.T, step string) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		buf := make([]byte, 4096)
		_, _ = conn.Write([]byte("220 hi\r\n"))
		for {
			n, err := conn.Read(buf)
			if err != nil {
				return
			}
			line := strings.ToUpper(string(buf[:n]))
			switch {
			case strings.HasPrefix(line, "EHLO"), strings.HasPrefix(line, "HELO"):
				_, _ = conn.Write([]byte("250 hi\r\n"))
			case strings.HasPrefix(line, step):
				_, _ = conn.Write([]byte("554 no\r\n"))
			case strings.HasPrefix(line, "DATA"):
				_, _ = conn.Write([]byte("354 go\r\n"))
			case strings.HasSuffix(line, "\r\n.\r\n") && step == "BODY":
				_, _ = conn.Write([]byte("554 no\r\n"))
			default:
				_, _ = conn.Write([]byte("250 ok\r\n"))
			}
		}
	}()
	_, portStr, _ := net.SplitHostPort(ln.Addr().String())
	port, _ := strconv.Atoi(portStr)
	return port
}

func sendVia(port int) Result {
	noTLS := false
	s := NewSMTPSender(config.SMTPConfig{Host: "127.0.0.1", Port: port, UseTLS: &noTLS}, "jane@example.org")
	return s.Send(context.Background(), Message{To: "privacy@acme.example", From: "jane@example.org", Subject: "x", Body: "hi"})
}

// A server that rejects each step surfaces as a failed send, not a hang.
func TestSendServerRejections(t *testing.T) {
	for _, step := range []string{"MAIL", "RCPT", "DATA", "BODY"} {
		if res := sendVia(fakeSMTP(t, step)); res.Success {
			t.Errorf("%s rejected but send succeeded", step)
		}
	}
}

// Once the body is accepted the mail is out: a failed QUIT is still a send,
// or history marks it failed and the broker is mailed twice.
func TestSendQuitFailureIsSuccess(t *testing.T) {
	if res := sendVia(fakeSMTP(t, "QUIT")); !res.Success {
		t.Errorf("QUIT rejected after accepted body: %+v", res)
	}
}

// A broker refusing the recipient keeps its code; the server's words and any
// other failure stay sanitized.
func TestSanitizeSMTPErrorRecipientRejected(t *testing.T) {
	rcpt := &stepError{what: "recipient rejected", recipient: true, err: &textproto.Error{Code: 550, Msg: "5.1.1 no such user mail.secret-host.example"}}
	got := sanitizeSMTPError(fmt.Errorf("wrapped: %w", rcpt), "smtp.gmail.com").Error()
	if got != "recipient rejected by server (550)" {
		t.Errorf("got %q", got)
	}
	sender := &stepError{what: "sender rejected", err: &textproto.Error{Code: 550, Msg: "5.7.1 nope"}}
	if got := sanitizeSMTPError(sender, "smtp.gmail.com").Error(); got != "SMTP error: check your configuration" {
		t.Errorf("sender step -> %q", got)
	}
	transient := &stepError{what: "recipient rejected", recipient: true, err: &textproto.Error{Code: 451, Msg: "try later"}}
	if got := sanitizeSMTPError(transient, "smtp.gmail.com").Error(); strings.Contains(got, "451") {
		t.Errorf("4xx should not be reported as a rejection: %q", got)
	}
}
