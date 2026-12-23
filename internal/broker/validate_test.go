// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package broker

import (
	"fmt"
	"strings"
	"testing"

	"github.com/drumandbytes/delistd/data"
)

func TestEmbeddedBrokerDataValid(t *testing.T) {
	if _, err := Validate(data.BrokersYAML, MinSaneBrokerCount); err != nil {
		t.Fatalf("embedded data/brokers.yaml is invalid:\n%v", err)
	}
}

func TestEmbeddedVerifiedDataValid(t *testing.T) {
	if _, err := Validate(data.BrokersVerifiedYAML, MinVerifiedBrokerCount); err != nil {
		t.Fatalf("embedded data/brokers-verified.yaml is invalid:\n%v", err)
	}
}

func TestValidateCatchesProblems(t *testing.T) {
	cases := []struct {
		name string
		yaml string
		want string
	}{
		{"truncated", "brokers:\n  - id: a\n    name: A\n    region: us\n", "truncated"},
		{"duplicate id", fillerYAML("  - id: filler-0\n    name: Dup\n    region: us\n"), "duplicate id"},
		{"missing name", fillerYAML("  - id: lonely\n    region: us\n"), "missing name"},
		{"path traversal id", fillerYAML("  - id: \"../evil\"\n    name: Evil\n    region: us\n"), "id must match"},
		{"space in id", fillerYAML("  - id: \"a b\"\n    name: Space\n    region: us\n"), "id must match"},
		{"slash in id", fillerYAML("  - id: \"a/b\"\n    name: Slash\n    region: us\n"), "id must match"},
		{"leading dot id", fillerYAML("  - id: \".hidden\"\n    name: Dot\n    region: us\n"), "id must match"},
		{"missing id", fillerYAML("  - name: No ID\n    region: us\n"), "missing id"},
		{"unknown region", fillerYAML("  - id: weird\n    name: Weird\n    region: usa\n"), "unknown region"},
		{"implausible email", fillerYAML("  - id: bade\n    name: Bad Email\n    region: us\n    email: not-an-email\n"), "implausible email"},
		{"mailto query in email", fillerYAML("  - id: bcc\n    name: Bcc\n    region: us\n    email: \"privacy@x.com?bcc=me%40evil.com\"\n"), "implausible email"},
		{"two addresses", fillerYAML("  - id: two\n    name: Two\n    region: us\n    email: \"a@x.com,b@evil.com\"\n"), "implausible email"},
		{"malformed opt_out_url", fillerYAML("  - id: badurl\n    name: Bad URL\n    region: us\n    opt_out_url: \"javascript:alert(1)\"\n"), "opt_out_url"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Validate([]byte(tc.yaml), MinSaneBrokerCount)
			if err == nil {
				t.Fatalf("expected an error mentioning %q, got nil", tc.want)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error %q does not mention %q", err.Error(), tc.want)
			}
		})
	}
}

func TestValidateAllowsUpperCaseIDAndFileNameIsCaseSafe(t *testing.T) {
	if _, err := Validate([]byte(fillerYAML("  - id: Upper\n    name: Upper\n    region: us\n")), MinSaneBrokerCount); err != nil {
		t.Fatalf("upper-case id rejected: %v", err)
	}
	if got := FileName("acme"); got != "acme" {
		t.Errorf("lower-case id changed: %q", got)
	}
	a, b := FileName("Acme"), FileName("ACME")
	if a == b || strings.EqualFold(a, b) || a == FileName("acme") || !strings.HasPrefix(a, "acme-") {
		t.Errorf("FileName collides or is not lower-cased: %q %q", a, b)
	}
	if a != strings.ToLower(a) {
		t.Errorf("FileName not lower case: %q", a)
	}
}

func TestSelectFiltersRecipients(t *testing.T) {
	db := &BrokerDatabase{Brokers: []Broker{
		{ID: "alpha", Name: "Alpha", Region: "us", Category: "marketing"},
		{ID: "beta", Name: "Beta", Region: "eu", Category: "people-search"},
		{ID: "gamma", Name: "Gamma", Region: "global", Category: "marketing"},
	}}

	got := db.Select([]string{" alpha ", "gamma"}, []string{"global", "us"}, []string{"marketing"}, []string{"gamma"}, nil)
	if len(got) != 1 || got[0].ID != "alpha" {
		t.Fatalf("Select returned %+v, want alpha", got)
	}
	if unknown := db.UnknownIDs([]string{"alpha", "missing", " MISSING "}); len(unknown) != 1 || unknown[0] != "missing" {
		t.Fatalf("UnknownIDs returned %v", unknown)
	}
}

func TestValidateAcceptsGoodData(t *testing.T) {
	if _, err := Validate([]byte(fillerYAML("")), MinSaneBrokerCount); err != nil {
		t.Fatalf("expected valid, got: %v", err)
	}
}

// fillerYAML returns a brokers document with MinSaneBrokerCount valid entries
// plus whatever extra entry lines the caller appends.
func fillerYAML(extra string) string {
	var b strings.Builder
	b.WriteString("brokers:\n")
	for i := 0; i < MinSaneBrokerCount; i++ {
		fmt.Fprintf(&b, "  - id: filler-%d\n    name: Filler %d\n    region: us\n    email: privacy@filler%d.example\n", i, i, i)
	}
	b.WriteString(extra)
	return b.String()
}

// Vendors that only know device IDs must not be mailed: a name-and-email letter
// matches nothing there.
func TestEmbeddedDeviceIDBrokersHaveNoEmail(t *testing.T) {
	for name, raw := range map[string][]byte{"brokers.yaml": data.BrokersYAML, "brokers-verified.yaml": data.BrokersVerifiedYAML} {
		db, err := Validate(raw, 1)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		for _, b := range db.Brokers {
			if b.Category == DeviceIDCategory && b.Email != "" {
				t.Errorf("%s: %s is %s but has an email", name, b.ID, DeviceIDCategory)
			}
		}
	}
}
