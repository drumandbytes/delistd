// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package config

import (
	"slices"
	"testing"
)

func TestMailboxProfileIDs(t *testing.T) {
	shared := EmailConfig{SMTP: SMTPConfig{Host: "smtp.gmail.com", Username: "me@gmail.com"}}
	own := EmailConfig{SMTP: SMTPConfig{Host: "SMTP.gmail.com", Username: "ME@gmail.com"}} // same account, other case
	other := EmailConfig{SMTP: SMTPConfig{Host: "smtp.gmail.com", Username: "spouse@gmail.com"}}
	cfg := &Config{Email: shared, Profiles: []NamedProfile{
		{ID: "alice"},
		{ID: "bob"}, // falls back to the shared account
		{ID: "carol", Mail: &MailConfig{Email: &own}},
		{ID: "dave", Mail: &MailConfig{Email: &other}},
	}}
	got := cfg.MailboxProfileIDs(cfg.Profiles[0])
	slices.Sort(got)
	if want := []string{"alice", "bob", "carol"}; !slices.Equal(got, want) {
		t.Errorf("alice's mailbox = %v, want %v", got, want)
	}
	if got := cfg.MailboxProfileIDs(cfg.Profiles[3]); !slices.Equal(got, []string{"dave"}) {
		t.Errorf("dave's mailbox = %v, want only dave", got)
	}
	if got := (&Config{}).MailboxProfileIDs(NamedProfile{ID: "x"}); !slices.Equal(got, []string{"x"}) {
		t.Errorf("unconfigured = %v", got)
	}
}
