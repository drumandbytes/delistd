// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

//go:build !race

package config

import "testing"

// Lowering this weakens every stored password, and changing it at all stops
// existing ones from opening.
func TestPassphraseKeyCost(t *testing.T) {
	if pbkdf2Rounds != 600_000 {
		t.Errorf("pbkdf2Rounds = %d, want 600000", pbkdf2Rounds)
	}
}
