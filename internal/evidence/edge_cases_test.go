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
		"lgpd":      "LGPD",
		"lfpdppp":   "LFPDPPP",
		"lpdp":      "25.326",
		"popia":     "POPIA",
		"pdpasg":    "PDPA 2012",
		"pdpohk":    "Cap. 486",
		"privacyau": "Privacy Act 1988",
		"pdpleg":    "Law 151/2020",
		"pdplae":    "PDPL",
		"pdpams":    "Act 709",
		"pdpatw":    "PDPA",
		"pdplsa":    "PDPL",
		"pdplvn":    "Luật BVDLCN",
		"uupdp":     "UU PDP",
		"pipl":      "PIPL",
		"fz152":     "152-FZ",
		"kvkk":      "KVKK",
		"pipa":      "PIPA",
		"appi":      "APPI",
		"lgpd.pt":   "LGPD", // language suffix is ignored
	} {
		if got := legalBasisFor(tmpl); !strings.Contains(got, want) {
			t.Errorf("legalBasisFor(%q) = %q, want it to mention %q", tmpl, got, want)
		}
	}
}

func TestDeadlineForLocalLawTemplatesIsThirtyDays(t *testing.T) {
	sent := time.Date(2026, 1, 31, 12, 0, 0, 0, time.UTC)
	for _, tmpl := range []string{"lgpd", "lfpdppp", "lpdp", "popia", "appi", "pipa", "kvkk", "fz152", "pipl", "uupdp", "pdplvn", "pdplsa", "pdpatw", "pdpams", "pdplae", "pdpams", "pdplvn", "pdplae", "pdpleg", "pdpasg", "privacyau", "unknown"} {
		if got := deadlineFor(tmpl, sent); !got.Equal(sent.AddDate(0, 0, 30)) {
			t.Errorf("deadlineFor(%q) = %v", tmpl, got)
		}
	}
}

func TestDeadlineForHongKongIsFortyDays(t *testing.T) {
	sent := time.Date(2026, 1, 31, 12, 0, 0, 0, time.UTC)
	if got := deadlineFor("pdpohk", sent); !got.Equal(sent.AddDate(0, 0, 40)) {
		t.Errorf("deadlineFor(pdpohk) = %v", got)
	}
}

func TestDeadlineForAIProviderIsOneMonth(t *testing.T) {
	sent := time.Date(2026, 1, 31, 12, 0, 0, 0, time.UTC)
	if got := deadlineFor("ai-provider", sent); !got.Equal(time.Date(2026, 2, 28, 12, 0, 0, 0, time.UTC)) {
		t.Errorf("deadlineFor(ai-provider) = %v", got)
	}
	if !strings.Contains(legalBasisFor("ai-provider"), "21 (objection") {
		t.Error("legal basis does not cite Article 21")
	}
}
