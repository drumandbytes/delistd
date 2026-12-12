// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package config

import "testing"

func TestAccountRepliesModeDefaultsToFolder(t *testing.T) {
	for in, want := range map[string]string{
		"":       AccountRepliesFolder,
		"folder": AccountRepliesFolder,
		"bogus":  AccountRepliesFolder,
		"READ":   AccountRepliesFolder, // case-sensitive: an unknown value is not guessed
		"read":   AccountRepliesRead,
		"label":  AccountRepliesLabel,
		"leave":  AccountRepliesLeave,
	} {
		if got := (InboxConfig{AccountReplies: in}).AccountRepliesMode(); got != want {
			t.Errorf("AccountRepliesMode(%q) = %q, want %q", in, got, want)
		}
	}
}
