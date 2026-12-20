// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/drumandbytes/delistd/internal/history"
)

const listedBrokers = `brokers:
  - id: finder
    name: Finder
    email: p@finder.example
    website: https://www.finder.example
    search_url: https://www.finder.example/n/{first}-{last}
    region: us
    category: people-search
  - id: plain
    name: Plain
    email: p@plain.example
    website: https://plain.example
    region: us
    category: background-check
  - id: untouched
    name: Untouched
    email: p@untouched.example
    website: https://untouched.example
    region: us
    category: people-search
  - id: mailer
    name: Mailer
    email: p@mailer.example
    website: https://mailer.example
    region: us
    category: marketing
`

func listedEnv(t *testing.T) *cliEnv {
	e := newCLIEnv(t, manualConfig)
	if err := os.WriteFile(e.brokersPath, []byte(listedBrokers), 0o600); err != nil {
		t.Fatal(err)
	}
	st, err := history.NewStore(history.DBPathFor(e.cfgPath))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	for _, id := range []string{"finder", "plain", "mailer"} {
		if err := st.Add(&history.Record{ProfileID: "default", BrokerID: id, BrokerName: id, Email: id + "@x.example",
			Template: "gdpr", Status: history.StatusSent, SentAt: time.Now().AddDate(0, -2, 0)}); err != nil {
			t.Fatal(err)
		}
	}
	return e
}

func TestListedListsContactedPeopleSearchOnly(t *testing.T) {
	e := listedEnv(t)
	out, err := e.run(t, "", "--profile", "default", "listed")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "https://www.finder.example/n/Jane-Doe", "https://plain.example", "search by hand")
	for _, no := range []string{"untouched", "mailer"} {
		if strings.Contains(out, no) {
			t.Errorf("%s listed:\n%s", no, out)
		}
	}
	if _, err := e.run(t, "", "--profile", "default", "listed", "--format", "xml"); err == nil {
		t.Error("bad format accepted")
	}
}

func TestListedMarkAndJSON(t *testing.T) {
	e := listedEnv(t)
	for _, args := range [][]string{
		{"mark", "finder"},                         // no result
		{"mark", "finder", "--listed", "--unsure"}, // two results
		{"mark", "nobody", "--listed"},             // unknown broker
		{"mark", "untouched", "--listed"},          // never contacted
		{"mark", "finder", "--listed", "--note", strings.Repeat("x", 201)},
	} {
		if _, err := e.run(t, "", append([]string{"--profile", "default", "listed"}, args...)...); err == nil {
			t.Errorf("%v accepted", args)
		}
	}
	if out, err := e.run(t, "", "--profile", "default", "listed", "mark", "finder", "--listed", "--note", " saw me "); err != nil {
		t.Fatal(err)
	} else {
		mustContain(t, out, "Finder: listed")
	}
	out, err := e.run(t, "", "--profile", "default", "listed", "--format", "json")
	if err != nil {
		t.Fatal(err)
	}
	var got []listedEntry
	if err := json.Unmarshal([]byte(out), &got); err != nil || len(got) != 2 {
		t.Fatalf("json = %q, %v", out, err)
	}
	f := got[0]
	if f.BrokerID != "finder" || f.LinkKind != "search" || f.LastCheck != "listed" || f.Note != "saw me" || f.LastCheckedAt == nil {
		t.Errorf("finder = %+v", f)
	}
	if got[1].LinkKind != "website" || got[1].LastCheck != "" {
		t.Errorf("plain = %+v", got[1])
	}
	// the other profile has contacted nobody
	if out, _ := e.run(t, "", "--profile", "spouse", "listed", "--format", "json"); strings.TrimSpace(out) != "[]" {
		t.Errorf("spouse sees %q", out)
	}
	// a listed mark newer than the send makes the confirmed-or-waiting broker eligible; the text view shows the mark
	out, _ = e.run(t, "", "--profile", "default", "listed")
	mustContain(t, out, "[listed ")
	// the store strips control characters from a CLI note
	if _, err := e.run(t, "", "--profile", "default", "listed", "mark", "finder", "--unsure", "--note", "a\nb\x1b[31mc"); err != nil {
		t.Fatal(err)
	}
	out, _ = e.run(t, "", "--profile", "default", "listed", "--format", "json")
	if strings.Contains(out, `\u001b`) || strings.Contains(out, `\n`) || !strings.Contains(out, "ab[31mc") {
		t.Errorf("note not sanitized: %q", out)
	}
}
