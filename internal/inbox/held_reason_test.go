// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package inbox

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/emersion/go-imap"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/history"
)

// The exact cause must survive from the raw headers to the stored reply.
func TestHeldReplySaysWhy(t *testing.T) {
	const ar = "Authentication-Results: "
	for _, tc := range []struct{ name, server, hdr, want string }{
		{"no header", "imap.host.example", "References: <a@b>", history.HeldNoResults},
		{"unknown server", "imap.host.example", ar + "MX.other.example. 1; dmarc=pass", history.HeldUnknownServer + "mx.other.example"},
		{"id that is not a hostname", "imap.host.example", ar + `"<b>mx.evil.example</b>"; dmarc=pass`, history.HeldUnknownServer},
		{"overlong id", "imap.host.example", ar + strings.Repeat("a", 100) + ".example; dmarc=pass", history.HeldUnknownServer},
		{"no id", "imap.host.example", ar + "dmarc=pass", history.HeldUnknownServer},
		{"icloud incomplete", "imap.mail.me.com", ar + "dmarc.icloud.com; dmarc=pass", history.HeldICloudOrder},
		{"checks failed", "imap.host.example", ar + "mx.host.example; dmarc=fail", history.HeldNotPassed},
		{"verified", "imap.host.example", ar + "mx.host.example; dmarc=pass", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store, err := history.NewStore(filepath.Join(t.TempDir(), "history.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = store.Close() }()
			m := &Monitor{config: config.InboxConfig{Server: tc.server}, brokers: map[string]broker.Broker{"broker.example": {ID: "acme", Name: "Acme"}}}
			msg, section := messageWith("From: privacy@broker.example\r\n\r\nWe do not hold any personal data about you.\r\n")
			msg.Body[&imap.BodySectionName{BodyPartName: referencesSection.BodyPartName}] = bytes.NewReader([]byte(tc.hdr + "\r\n\r\n"))
			e, err := m.parseMessage(msg, section)
			if err != nil {
				t.Fatal(err)
			}
			e.ReceivedAt = time.Now()
			for _, reclassify := range []bool{false, true} {
				if _, _, err := RecordReply(store, e, reclassify); err != nil {
					t.Fatal(err)
				}
				rows, err := store.GetAllBrokerResponses()
				if err != nil || len(rows) != 1 {
					t.Fatalf("rows = %v, %v", rows, err)
				}
				if r := rows[0]; r.HeldReason != tc.want || r.Unverified != (tc.want != "") || (history.HeldText(r.HeldReason) != "") != (tc.want != "") {
					t.Errorf("reclassify %v: reason %q (unverified %v), want %q", reclassify, r.HeldReason, r.Unverified, tc.want)
				}
			}
		})
	}
}
