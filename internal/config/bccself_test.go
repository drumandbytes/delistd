// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package config

import (
	"slices"
	"testing"
)

func TestEffectiveDailyLimit(t *testing.T) {
	for _, tc := range []struct {
		limit int
		copy  bool
		want  int
	}{
		{0, false, DefaultDailySendLimit}, {7, false, 7},
		{0, true, DefaultDailySendLimit / 2}, {450, true, 225}, {7, true, 3}, {1, true, 1},
	} {
		if got := (Options{DailySendLimit: tc.limit, BCCSelf: tc.copy}).EffectiveDailyLimit(); got != tc.want {
			t.Errorf("limit %d, copy %v: got %d, want %d", tc.limit, tc.copy, got, tc.want)
		}
	}
}

func TestOwnAddresses(t *testing.T) {
	c := &Config{
		Email: EmailConfig{From: "Jane Doe <Jane@example.org>"},
		Inbox: InboxConfig{Email: "login@example.net"},
		Profiles: []NamedProfile{{ID: "default"}, {ID: "sam", Mail: &MailConfig{Email: &EmailConfig{From: "sam@example.com"}}},
			{ID: "new", Mail: &MailConfig{Email: &EmailConfig{}}}},
	}
	if got, want := c.OwnAddresses(), []string{"jane@example.org", "login@example.net", "sam@example.com"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
