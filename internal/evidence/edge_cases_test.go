// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package evidence

import (
	"strings"
	"testing"
	"time"
)

func TestLegalBasisForLocalLawTemplates(t *testing.T) {
	for tmpl, want := range map[string]string{
		"lgpd":    "LGPD",
		"lfpdppp": "LFPDPPP",
		"lpdp":    "25.326",
		"popia":   "POPIA",
		"lgpd.pt": "LGPD", // language suffix is ignored
	} {
		if got := legalBasisFor(tmpl); !strings.Contains(got, want) {
			t.Errorf("legalBasisFor(%q) = %q, want it to mention %q", tmpl, got, want)
		}
	}
}

func TestDeadlineForLocalLawTemplatesIsThirtyDays(t *testing.T) {
	sent := time.Date(2026, 1, 31, 12, 0, 0, 0, time.UTC)
	for _, tmpl := range []string{"lgpd", "lfpdppp", "lpdp", "popia", "unknown"} {
		if got := deadlineFor(tmpl, sent); !got.Equal(sent.AddDate(0, 0, 30)) {
			t.Errorf("deadlineFor(%q) = %v", tmpl, got)
		}
	}
}
