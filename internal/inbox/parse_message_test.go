// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package inbox

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/emersion/go-imap"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/config"
)

func messageWith(raw string) (*imap.Message, *imap.BodySectionName) {
	section := &imap.BodySectionName{}
	return &imap.Message{
		Uid: 7,
		Envelope: &imap.Envelope{
			Subject:   "Re: your request",
			MessageId: "<abc@broker.example>",
			From:      []*imap.Address{{PersonalName: "Privacy Team", MailboxName: "privacy", HostName: "Broker.Example"}},
		},
		Body: map[*imap.BodySectionName]imap.Literal{section: bytes.NewReader([]byte(raw))},
	}, section
}

func TestParseMessageBodiesAndBrokerMatch(t *testing.T) {
	m := &Monitor{brokers: map[string]broker.Broker{"broker.example": {ID: "acme", Name: "Acme Data"}}}

	const both = "From: privacy@broker.example\r\nMIME-Version: 1.0\r\nContent-Type: multipart/alternative; boundary=BB\r\n\r\n" +
		"--BB\r\nContent-Type: text/plain\r\n\r\nWe deleted your data.\r\n" +
		"--BB\r\nContent-Type: text/html\r\n\r\n<p>We <b>deleted</b> your data.</p>\r\n--BB--\r\n"
	msg, section := messageWith(both)
	email, err := m.parseMessage(msg, section)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(email.Body, "We deleted your data.") || !strings.Contains(email.HTMLBody, "<b>deleted</b>") {
		t.Fatalf("plain=%q html=%q", email.Body, email.HTMLBody)
	}
	// The sender domain is matched case-insensitively to a catalog broker.
	if email.BrokerID != "acme" || email.BrokerName != "Acme Data" || email.FromDomain != "broker.example" || email.MessageID != "<abc@broker.example>" || email.FromName != "Privacy Team" {
		t.Fatalf("envelope fields: %+v", email)
	}

	const htmlOnly = "From: privacy@broker.example\r\nMIME-Version: 1.0\r\nContent-Type: text/html\r\n\r\n<p>No records found.</p>\r\n"
	msg, section = messageWith(htmlOnly)
	email, err = m.parseMessage(msg, section)
	if err != nil || email.Body != "" || !strings.Contains(email.HTMLBody, "No records found.") {
		t.Fatalf("html-only: %+v %v", email, err)
	}
}

func TestParseMessageToleratesMissingOrBrokenBodies(t *testing.T) {
	m := &Monitor{}

	// No body section at all: the envelope is still returned.
	msg := &imap.Message{Envelope: &imap.Envelope{Subject: "only headers"}}
	email, err := m.parseMessage(msg, &imap.BodySectionName{})
	if err != nil || email.Subject != "only headers" || email.Body != "" {
		t.Fatalf("no body: %+v %v", email, err)
	}

	// Not an RFC 822 message: no body, but no failure either.
	msg, section := messageWith("\x00\x01 not a mail message")
	email, err = m.parseMessage(msg, section)
	if err != nil || email.Body != "" || email.HTMLBody != "" {
		t.Fatalf("garbage: %+v %v", email, err)
	}
}

// Brokers in Europe still send ISO-8859-1 and windows-125x mail. Without a
// charset reader the body failed to decode and arrived empty, so the reply was
// classified blind and its links were lost.
func TestParseMessageDecodesLegacyCharsets(t *testing.T) {
	m := &Monitor{brokers: map[string]broker.Broker{}}
	for _, c := range []struct{ name, charset, raw, want string }{
		{"latin1 plain", "iso-8859-1", "Wir haben Ihre Daten gel\xf6scht (K\xfcndigung).", "gelöscht (Kündigung)"},
		{"windows-1257 plain", "windows-1257", "Dati ir dz\xe7sti, \xebkums.", "dzēsti"},
		{"latin1 html", "iso-8859-1", "<p>Fran\xe7ais: supprim\xe9</p>", "supprimé"},
	} {
		t.Run(c.name, func(t *testing.T) {
			ct := "text/plain"
			if strings.HasPrefix(c.raw, "<p>") {
				ct = "text/html"
			}
			raw := "From: privacy@broker.example\r\nMIME-Version: 1.0\r\nContent-Type: " + ct + "; charset=" + c.charset + "\r\nContent-Transfer-Encoding: 8bit\r\n\r\n" + c.raw + "\r\n"
			msg, section := messageWith(raw)
			email, err := m.parseMessage(msg, section)
			if err != nil {
				t.Fatal(err)
			}
			if got := email.Body + email.HTMLBody; !strings.Contains(got, c.want) {
				t.Errorf("body = %q, want it to contain %q", got, c.want)
			}
		})
	}
}

func TestParseMessageDatelessFallsBackToArrivalAndReadsAuthResults(t *testing.T) {
	m := &Monitor{config: config.InboxConfig{Server: "imap.mx.example"}, brokers: map[string]broker.Broker{"broker.example": {ID: "acme", Name: "Acme"}}}
	arrived := time.Date(2026, 9, 1, 10, 0, 0, 0, time.UTC)
	msg, section := messageWith("From: privacy@broker.example\r\n\r\nhi\r\n")
	msg.InternalDate = arrived
	msg.Body[&imap.BodySectionName{BodyPartName: referencesSection.BodyPartName}] = bytes.NewReader([]byte("References: <a@x> <b@x>\r\nAuthentication-Results: mx.example; dmarc=pass\r\nAuthentication-Results: forged; dmarc=fail\r\n\r\n"))
	e, err := m.parseMessage(msg, section)
	if err != nil {
		t.Fatal(err)
	}
	if !e.ReceivedAt.Equal(arrived) {
		t.Errorf("ReceivedAt = %v, want the arrival time", e.ReceivedAt)
	}
	if e.AuthResults != "mx.example; dmarc=pass" || len(e.References) != 2 || !e.Authenticated() {
		t.Errorf("auth=%q refs=%v", e.AuthResults, e.References)
	}
}

func TestTrustedAuthResults(t *testing.T) {
	forged := "mx.google.com; dmarc=pass header.from=acme.example"
	for _, tc := range []struct {
		name, server, authID, value string
		want                        bool
	}{
		{"own domain", "imap.host.example", "", "mx.host.example; dmarc=pass", true},
		{"own domain exact", "host.example", "", "host.example; dmarc=pass", true},
		{"forged foreign id on a self-hosted inbox", "imap.host.example", "", forged, false},
		{"forged id that only ends like ours", "imap.host.example", "", "evilhost.example; dmarc=pass", false},
		{"no authserv-id", "imap.host.example", "", "dmarc=pass header.from=acme.example", false},
		{"gmail", "imap.gmail.com", "", forged, true},
		{"gmail id on a non-gmail host", "mail.host.example", "", forged, false},
		{"fastmail unlisted", "imap.fastmail.com", "", "mx5.messagingengine.com; dkim=pass", false},
		{"fastmail with auth_server_id", "imap.fastmail.com", "messagingengine.com", "mx5.messagingengine.com; dkim=pass", true},
		{"outlook with an unknown id", "outlook.office365.com", "", "spf.protection.outlook.com; dmarc=pass", false},
		{"icloud", "imap.mail.me.com", "", "dmarc.icloud.com; dmarc=pass", true},
		{"icloud id on another host", "imap.host.example", "", "dmarc.icloud.com; dmarc=pass", false},
		{"yahoo", "imap.mail.yahoo.com", "", "mta1310.mail.bf1.yahoo.com; dkim=pass", true},
		{"outlook without id", "outlook.office365.com", "", "spf=pass smtp.mailfrom=x; dmarc=pass", true},
		{"override", "imap.host.example", "relay.other.example", "relay.other.example; dmarc=pass", true},
		{"override replaces the defaults", "imap.host.example", "relay.other.example", "mx.host.example; dmarc=pass", false},
		{"empty", "imap.host.example", "", "", false},
	} {
		got := trustedAuthResults(config.InboxConfig{Server: tc.server, AuthServerID: tc.authID}, tc.value) != ""
		if got != tc.want {
			t.Errorf("%s: trusted = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestReceiverAuthResults(t *testing.T) {
	const (
		bimi, arc = "bimi.icloud.com; bimi=none", "arc.icloud.com; arc=none"
		dmarcOK   = "dmarc.icloud.com; dmarc=pass header.from=acme.example"
		dmarcNone = "dmarc.icloud.com; dmarc=none header.from=acme.example"
		dkimOK    = "dkim-verifier.icloud.com; dkim=pass (2048-bit key) header.d=acme.example header.i=@acme.example"
		dkimNone  = "dkim-verifier.icloud.com; dkim=none"
		dkimESP   = "dkim-verifier.icloud.com; dkim=pass header.d=esp.example"
		spf       = "spf.icloud.com; spf=pass smtp.mailfrom=acme.example"
	)
	for _, tc := range []struct {
		name, server, authID string
		values               []string
		want                 bool
	}{
		{"icloud dmarc", "imap.mail.me.com", "", []string{bimi, arc, dmarcOK, dkimNone, spf}, true},
		{"icloud dkim", "imap.mail.me.com", "", []string{bimi, arc, dmarcNone, dkimOK, spf}, true},
		{"icloud with auth_server_id", "imap.mail.me.com", "icloud.com", []string{bimi, arc, dmarcOK, dkimOK, spf}, true},
		{"icloud without bimi and arc", "imap.mail.me.com", "", []string{dmarcOK, dkimNone, spf}, true},
		{"icloud second dkim signature is the sender's", "imap.mail.me.com", "", []string{bimi, arc, dmarcNone, dkimESP, dkimOK, spf}, true},
		{"icloud dkim only from the mailing service", "imap.mail.me.com", "", []string{bimi, arc, dmarcNone, dkimESP, spf}, false},
		{"icloud no dmarc", "imap.mail.me.com", "", []string{bimi, arc, dkimOK, spf}, false},
		{"icloud no dkim", "imap.mail.me.com", "", []string{bimi, arc, dmarcOK, spf}, false},
		{"icloud no spf", "imap.mail.me.com", "", []string{bimi, arc, dmarcOK, dkimOK}, false},
		{"icloud out of order", "imap.mail.me.com", "", []string{bimi, dkimOK, dmarcOK, spf}, false},
		{"icloud nothing passes", "imap.mail.me.com", "", []string{bimi, arc, dmarcNone, dkimNone, spf}, false},
		{"icloud forged below the block", "imap.mail.me.com", "", []string{bimi, arc, dmarcNone, dkimNone, spf, dmarcOK}, false},
		{"icloud forged dkim on an unsigned mail", "imap.mail.me.com", "", []string{bimi, arc, dmarcNone, spf, dkimOK}, false},
		{"icloud repeated dmarc", "imap.mail.me.com", "", []string{bimi, arc, dmarcNone, dmarcOK, dkimNone, spf}, false},
		{"icloud unknown icloud.com id", "imap.mail.me.com", "", []string{bimi, arc, dmarcNone, dkimNone, "x.icloud.com; dmarc=pass", spf}, false},
		{"icloud repeated dmarc with a version", "imap.mail.me.com", "", []string{bimi, arc, dmarcNone, "dmarc.icloud.com 1; dmarc=pass", dkimNone, spf}, false},
		{"icloud untrusted id inside the block", "imap.mail.me.com", "", []string{bimi, "mx.evil.example; dmarc=pass", dmarcOK, dkimOK, spf}, false},
		{"gmail forged second header", "imap.gmail.com", "", []string{"mx.google.com; spf=pass", "mx.google.com; dmarc=pass"}, false},
		{"self-hosted forged second header", "imap.host.example", "mx.host.example", []string{"mx.host.example; dmarc=fail", "mx.host.example; dmarc=pass"}, false},
		{"none", "imap.mail.me.com", "", nil, false},
	} {
		results, _ := receiverAuthResults(config.InboxConfig{Server: tc.server, AuthServerID: tc.authID}, tc.values)
		e := &Email{FromDomain: "acme.example", AuthResults: results}
		if got := e.Authenticated(); got != tc.want {
			t.Errorf("%s: authenticated = %v, want %v (read %q)", tc.name, got, tc.want, e.AuthResults)
		}
	}
}

func TestParseMessageIgnoresForgedAuthResults(t *testing.T) {
	arrive := func(server, hdr string) *Email {
		m := &Monitor{config: config.InboxConfig{Server: server}, brokers: map[string]broker.Broker{"broker.example": {ID: "acme"}}}
		msg, section := messageWith("From: privacy@broker.example\r\n\r\nhi\r\n")
		msg.Body[&imap.BodySectionName{BodyPartName: referencesSection.BodyPartName}] = bytes.NewReader([]byte(hdr + "\r\n\r\n"))
		e, err := m.parseMessage(msg, section)
		if err != nil {
			t.Fatal(err)
		}
		return e
	}
	if e := arrive("imap.host.example", "Authentication-Results: x; dmarc=pass"); e.AuthResults != "" || e.Authenticated() {
		t.Errorf("forged header believed: %q", e.AuthResults)
	}
	if e := arrive("imap.host.example", "Authentication-Results: mx.host.example; dmarc=pass"); !e.Authenticated() {
		t.Errorf("own server's header ignored: %q", e.AuthResults)
	}
	if e := arrive("imap.mail.me.com", "Authentication-Results: bimi.icloud.com; bimi=none\r\nAuthentication-Results: dmarc.icloud.com; dmarc=pass header.from=broker.example\r\nAuthentication-Results: dkim-verifier.icloud.com; dkim=none\r\nAuthentication-Results: spf.icloud.com; spf=pass"); !e.Authenticated() {
		t.Errorf("iCloud's second header ignored: %q", e.AuthResults)
	}
}

func TestParseMessageReadsBounceParts(t *testing.T) {
	m := NewMonitor(config.InboxConfig{Email: "me@delistd.example"}, nil)
	const original = "From: us@x\r\nMessage-ID: <Ours-9@delistd.example>\r\nSubject: Erasure request\r\n\r\nPlease erase my data.\r\n"
	failed := func(addr string) string { return "Final-Recipient: rfc822; " + addr + "\r\nAction: failed\r\n" }
	for name, tc := range map[string]struct{ status, originalType string }{
		"headers only":            {failed("privacy@acme.example"), "text/rfc822-headers"},
		"whole original":          {failed("privacy@acme.example"), "message/rfc822"},
		"whole original attached": {failed("privacy@acme.example"), "message/rfc822\r\nContent-Disposition: attachment; filename=original.eml"},
		"headers attached":        {failed("privacy@acme.example"), "text/rfc822-headers\r\nContent-Disposition: attachment"},
		"forwarded address":       {"Final-Recipient: rfc822; box7@host.example\r\nOriginal-Recipient: rfc822;privacy@acme.example\r\nAction: failed\r\n", "message/rfc822"},
		"own copy failed too":     {failed("me@delistd.example") + "\r\n" + failed("privacy@acme.example"), "message/rfc822"},
		"another only delayed":    {"Final-Recipient: rfc822; slow@host.example\r\nAction: delayed\r\n\r\n" + failed("privacy@acme.example"), "message/rfc822"},
	} {
		t.Run(name, func(t *testing.T) {
			msg, section := messageWith("From: Mail Delivery Subsystem <mailer-daemon@mx.example>\r\nSubject: Undeliverable\r\nContent-Type: multipart/report; report-type=delivery-status; boundary=B\r\n\r\n" +
				"--B\r\nContent-Type: text/plain\r\n\r\nYour mail from us@sender.example failed.\r\n" +
				"--B\r\nContent-Type: message/delivery-status\r\n\r\nReporting-MTA: dns; mx.example\r\n\r\n" + tc.status +
				"\r\n--B\r\nContent-Type: " + tc.originalType + "\r\n\r\n" + original + "--B--\r\n")
			e, err := m.parseMessage(msg, section)
			if err != nil {
				t.Fatal(err)
			}
			if ids := e.QuotedMessageIDs(); len(ids) != 1 || ids[0] != "<Ours-9@delistd.example>" {
				t.Errorf("ids = %v", ids)
			}
			if got := ExtractBouncedRecipient(e); got != "privacy@acme.example" {
				t.Errorf("recipient = %q", got)
			}
			if strings.Contains(e.Body, "erase my data") {
				t.Error("the attached original was read as the bounce's own text")
			}
		})
	}
}

func TestBrokerForSubdomain(t *testing.T) {
	m := NewMonitor(config.InboxConfig{}, []broker.Broker{
		{ID: "intelius", Name: "Intelius", Email: "privacy@intelius.com"},
		{ID: "experian", Name: "Experian", Email: "privacy@experian.com"},
		{ID: "experian-uk", Name: "Experian UK", Email: "privacy@uk.experian.com"},
		{ID: "hubspot", Name: "HubSpot", Email: "privacy@hubspot.com"},
		{ID: "acme", Name: "Acme", Email: "privacy@acme.co.uk"},
	})
	for _, c := range []struct{ from, want string }{
		{"no_reply@mg.mailer.intelius.com", "intelius"},
		{"x@intelius.com", "intelius"},
		{"x@eu.uk.experian.com", "experian-uk"}, // the nearest indexed parent wins
		{"x@mail.experian.com", "experian"},
		{"x@help.acme.co.uk", "acme"},
		{"x@acme.co.uk.evil.example", ""},
		{"x@customer.hubspot.com", ""}, // a shared platform owns no subdomains
		{"x@hubspot.com", "hubspot"},
		{"x@co.uk", ""},
		{"x@notintelius.com", ""},
	} {
		domain := strings.ToLower(c.from[strings.Index(c.from, "@")+1:])
		b, ok := m.brokerFor(c.from, domain)
		if b.ID != c.want || ok != (c.want != "") {
			t.Errorf("%s -> %q, %v; want %q", c.from, b.ID, ok, c.want)
		}
	}
}
