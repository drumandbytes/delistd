// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"strings"
	"testing"

	"github.com/drumandbytes/delistd/internal/config"
)

func TestOutsideRegionsNote(t *testing.T) {
	eu := &config.Config{Options: config.Options{Regions: []string{"eu"}}}
	if out := captureStdout(t, func() { printOutsideRegionsNote(eu, "US") }); !strings.Contains(out, "options.regions is eu") {
		t.Errorf("no note for a US profile: %q", out)
	}
	if out := captureStdout(t, func() { printOutsideRegionsNote(eu, "Latvia") }); out != "" {
		t.Errorf("noted a European profile: %q", out)
	}
}
