// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package broker

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/drumandbytes/delistd/internal/testenv"
)

func TestValidateCatchesFieldProblems(t *testing.T) {
	for name, tc := range map[string]struct{ extra, want string }{
		"lower-case country": {"    countries: [de]\n", "countries entry"},
		"long country":       {"    countries: [DEU]\n", "countries entry"},
		"upper-case lang":    {"    language: DE\n", "language is not"},
		"bad researched":     {"    researched: last week\n", "researched is not YYYY-MM-DD"},
		"bad source":         {"    sources: [\"ftp://x.example\"]\n", "sources entry"},
		"bad website":        {"    website: \"javascript:alert(1)\"\n", "website is not"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := Validate([]byte(fillerYAML("  - id: probe\n    name: Probe\n    region: us\n"+tc.extra)), MinSaneBrokerCount)
			if err == nil || !strings.Contains(err.Error(), tc.want) || !strings.Contains(err.Error(), "(probe)") {
				t.Fatalf("err = %v, want a problem mentioning %q on probe", err, tc.want)
			}
		})
	}
	good := "    countries: [DE, FR]\n    language: de\n    researched: 2026-11-23\n    sources: [\"https://x.example/a\"]\n    website: https://x.example\n"
	if _, err := Validate([]byte(fillerYAML("  - id: probe\n    name: Probe\n    region: eu\n"+good)), MinSaneBrokerCount); err != nil {
		t.Errorf("valid entry rejected: %v", err)
	}
}

func TestDeadEmailsLoadAndAdd(t *testing.T) {
	testenv.SetHome(t, t.TempDir())
	if got, err := LoadDeadEmails(); err != nil || got != nil {
		t.Fatalf("no file: %v %v", got, err)
	}
	if err := AddDeadEmails(DeadEmail{Email: "a@x.example", Reason: "bounce", Date: "2026-01-02"}); err != nil {
		t.Fatal(err)
	}
	// a repeat (case-insensitive) is not stored twice, a new address is
	if err := AddDeadEmails(DeadEmail{Email: "A@X.example"}, DeadEmail{Email: "b@x.example"}); err != nil {
		t.Fatal(err)
	}
	got, err := LoadDeadEmails()
	if err != nil || len(got) != 2 || got[0].Reason != "bounce" || got[1].Email != "b@x.example" {
		t.Fatalf("dead emails = %+v, %v", got, err)
	}
	// adding nothing new leaves the file untouched
	before, _ := os.ReadFile(DeadEmailsPath())
	if err := AddDeadEmails(DeadEmail{Email: "b@x.example"}); err != nil {
		t.Fatal(err)
	}
	if after, _ := os.ReadFile(DeadEmailsPath()); string(after) != string(before) {
		t.Error("file rewritten without a change")
	}
}

func TestLoadDeadEmailsRejectsCorruptFile(t *testing.T) {
	testenv.SetHome(t, t.TempDir())
	p := DeadEmailsPath()
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("emails: [unclosed"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadDeadEmails(); err == nil || !strings.Contains(err.Error(), "failed to parse") {
		t.Errorf("err = %v", err)
	}
	if err := AddDeadEmails(DeadEmail{Email: "a@x.example"}); err == nil {
		t.Error("AddDeadEmails overwrote a corrupt file instead of failing")
	}
	if got, _ := os.ReadFile(p); string(got) != "emails: [unclosed" {
		t.Errorf("corrupt file was modified: %q", got)
	}
}
