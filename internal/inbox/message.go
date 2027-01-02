// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package inbox

import (
	"bufio"
	"io"
	"net/textproto"
	"regexp"
	"slices"
	"strings"

	"github.com/emersion/go-imap"
	// registers the readers for ISO-8859-x, windows-125x and the like; without
	// it a body in anything but UTF-8 or ASCII fails to decode and arrives empty
	_ "github.com/emersion/go-message/charset"
	"github.com/emersion/go-message/mail"
)

// referencesSection asks for the headers the envelope lacks: the thread, and
// the receiving server's verdict on the sender.
var referencesSection = &imap.BodySectionName{
	BodyPartName: imap.BodyPartName{Specifier: imap.HeaderSpecifier, Fields: []string{"References", "Authentication-Results"}},
	Peek:         true,
}

func (m *Monitor) parseHeaders(msg *imap.Message) (refs []string, authResults, authHeld string) {
	raw := msg.GetBody(referencesSection)
	if raw == nil {
		return nil, "", ""
	}
	hdr, _ := textproto.NewReader(bufio.NewReader(io.LimitReader(raw, 64<<10))).ReadMIMEHeader()
	authResults, authHeld = receiverAuthResults(m.config, hdr.Values("Authentication-Results"))
	return strings.Fields(hdr.Get("References")), authResults, authHeld
}

var messageIDHeader = regexp.MustCompile(`(?im)^message-id:[ \t]*<[^<>\s]+>`)

// QuotedMessageIDs lists the Message-IDs of the original message a bounce
// quotes: from its rfc822 part, or from the text when the MTA pasted the
// headers in.
func (e *Email) QuotedMessageIDs() []string {
	var out []string
	for _, h := range append(slices.Clone(e.QuotedIDs), messageIDHeader.FindAllString(e.Body+"\n"+PlainText(e.HTMLBody), -1)...) {
		_, id, _ := strings.Cut(h, ":")
		out = append(out, strings.TrimSpace(id))
	}
	return out
}

// maxMIMEPartBytes bounds each part read: anyone can mail this inbox.
const maxMIMEPartBytes = 10 << 20

// parseMessage builds an Email from an IMAP message: the envelope always, the
// first plain and HTML text parts when the body section was fetched. A message
// without an envelope is nil. A body that cannot be parsed gives an Email
// without a body, not an error.
func (m *Monitor) parseMessage(msg *imap.Message, section *imap.BodySectionName) (*Email, error) {
	if msg == nil || msg.Envelope == nil {
		return nil, nil
	}
	refs, authResults, authHeld := m.parseHeaders(msg)
	e := &Email{References: refs, AuthResults: authResults, AuthHeld: authHeld, UID: msg.Uid, MessageID: msg.Envelope.MessageId, InReplyTo: msg.Envelope.InReplyTo, Subject: msg.Envelope.Subject, ReceivedAt: msg.Envelope.Date, Arrived: msg.InternalDate}
	if e.ReceivedAt.IsZero() {
		e.ReceivedAt = e.Arrived // no Date header: the server's arrival time keeps status and dedupe working
	}
	if len(msg.Envelope.From) > 0 {
		from := msg.Envelope.From[0]
		e.From, e.FromName = from.Address(), from.PersonalName
		e.FromDomain = strings.ToLower(from.HostName)
	}
	if e.Own = m.isOwn(e.From); e.Own {
		// not a reply
	} else if b, ok := m.brokerFor(e.From, e.FromDomain); ok {
		e.BrokerID, e.BrokerName = b.ID, b.Name
	} else if b, ok := m.threadBroker(e); ok {
		e.BrokerID, e.BrokerName, e.ThreadMatched = b.ID, b.Name, true
	}

	raw := msg.GetBody(section)
	if raw == nil {
		return e, nil
	}
	reader, err := mail.CreateReader(raw)
	if err != nil {
		return e, nil
	}
	for {
		part, err := reader.NextPart()
		if err != nil { // io.EOF, or a part that cannot be read: keep what we have
			break
		}
		header, ok := part.Header.(interface {
			ContentType() (string, map[string]string, error)
		})
		if !ok {
			continue
		}
		kind, _, _ := header.ContentType()
		// go-message calls every part that is not text an attachment, the two
		// standard bounce parts included
		_, attached := part.Header.(*mail.AttachmentHeader)
		report := kind == "message/rfc822" || kind == "text/rfc822-headers" || kind == "message/delivery-status"
		if attached && !report {
			continue
		}
		text, _ := io.ReadAll(io.LimitReader(part.Body, maxMIMEPartBytes))
		switch {
		case kind == "message/delivery-status":
			e.failedRecipients = append(e.failedRecipients, statusRecipients(string(text))...)
		case report: // a bounce's copy of what we sent
			e.QuotedIDs = append(e.QuotedIDs, messageIDHeader.FindAllString(string(text), -1)...)
		case strings.HasPrefix(kind, "text/plain") && e.Body == "":
			e.Body = string(text)
		case strings.HasPrefix(kind, "text/html") && e.HTMLBody == "":
			e.HTMLBody = string(text)
		}
	}
	if m.ownCopyBounced(e) {
		e.Own, e.ThreadMatched, e.BrokerID, e.BrokerName = true, false, "", ""
	} else {
		e.failedRecipients = slices.DeleteFunc(e.failedRecipients, func(addrs []string) bool { return slices.ContainsFunc(addrs, m.isOwn) })
	}
	return e, nil
}
