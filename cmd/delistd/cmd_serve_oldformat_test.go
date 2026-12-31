// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"errors"
	"os"
	"testing"

	"github.com/drumandbytes/delistd/internal/config"
)

// The setup wizard opens for a config that doesn't load, and would save over a 1.x one.
func TestServeRefuses1xConfig(t *testing.T) {
	const old = "profile:\n  first_name: A\n  last_name: B\n  email: a@b.co\n"
	e := newCLIEnv(t, old)
	if _, err := e.run(t, "", "serve", "--port", "0"); !errors.Is(err, config.ErrOldFormat) {
		t.Fatalf("serve = %v, want ErrOldFormat", err)
	}
	if now, _ := os.ReadFile(e.cfgPath); string(now) != old {
		t.Errorf("config changed:\n%s", now)
	}
}
