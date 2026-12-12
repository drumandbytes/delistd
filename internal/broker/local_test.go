// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package broker

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/drumandbytes/delistd/internal/testenv"
)

// Your own entries survive update-brokers replacing the list, override a
// published entry by id instead of duplicating it, and apply to every list
// except an explicit --brokers file.
func TestLocalEntriesMergeOverEveryList(t *testing.T) {
	home := t.TempDir()
	testenv.SetHome(t, home)

	base, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	if err := SaveLocal(Broker{ID: "corner-shop", Name: "Corner Shop", Email: "privacy@corner.example", Region: "eu"}); err != nil {
		t.Fatal(err)
	}
	override := *base.FindByID("spokeo")
	override.Email = "new-privacy@spokeo.example"
	if err := SaveLocal(override); err != nil {
		t.Fatal(err)
	}

	check := func(name string, db *BrokerDatabase, err error, wantLen int) {
		t.Helper()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if db.FindByID("corner-shop") == nil || db.FindByID("spokeo").Email != "new-privacy@spokeo.example" || len(db.Brokers) != wantLen {
			t.Errorf("%s: local entries not merged (len %d, want %d)", name, len(db.Brokers), wantLen)
		}
	}
	db, err := Load("")
	check("embedded list", db, err, len(base.Brokers)+1)

	// what update-brokers writes: replaces ~/.delistd/brokers.yaml wholesale
	updated := filepath.Join(home, ".delistd", "brokers.yaml")
	if err := (&BrokerDatabase{Brokers: base.Brokers[:300]}).Save(updated); err != nil {
		t.Fatal(err)
	}
	db, err = Load("")
	check("after update-brokers", db, err, 301)

	verified, err := LoadList("", "", "verified")
	if err != nil || verified.FindByID("corner-shop") == nil {
		t.Errorf("verified list: own entry missing (%v)", err)
	}

	explicit, err := Load(updated)
	if err != nil || explicit.FindByID("corner-shop") != nil {
		t.Errorf("explicit --brokers file must be used as-is (%v)", err)
	}

	// re-saving the same id replaces, never duplicates
	if err := SaveLocal(Broker{ID: "corner-shop", Name: "Corner Shop Ltd", Region: "eu"}); err != nil {
		t.Fatal(err)
	}
	local, _ := LoadLocal()
	if len(local.Brokers) != 2 || local.FindByID("corner-shop").Name != "Corner Shop Ltd" {
		t.Errorf("local file = %+v", local.Brokers)
	}

	if err := os.WriteFile(LocalPath(), []byte("brokers: [oops"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(""); err == nil {
		t.Error("a broken local file must be reported, not silently ignored")
	}
}

func TestNewID(t *testing.T) {
	for in, want := range map[string]string{"Acme Data GmbH": "acme-data-gmbh", "Corner Shop OÜ": "corner-shop-ou", "Šķēle & Straße Ø": "skele-strasse-o", "": ""} {
		if got := NewID(in); got != want {
			t.Errorf("NewID(%q) = %q, want %q", in, got, want)
		}
	}
}

// A bounced address is recorded, not the entry: the rest of the published
// entry keeps updating, and a corrected address applies again.
func TestDeadEmailsClearOnlyTheCurrentAddress(t *testing.T) {
	testenv.SetHome(t, t.TempDir())
	list := UserBrokersPath()
	if err := os.MkdirAll(filepath.Dir(list), 0o700); err != nil {
		t.Fatal(err)
	}
	publish := func(email, notes string) {
		t.Helper()
		db := &BrokerDatabase{Brokers: []Broker{{ID: "acme", Name: "Acme", Email: email, Region: "eu", Notes: notes}}}
		if err := db.Save(list); err != nil {
			t.Fatal(err)
		}
	}
	publish("privacy@acme.example", "")
	if err := AddDeadEmails(DeadEmail{Email: "PRIVACY@acme.example", Reason: "bounce", Date: "2026-01-02"}); err != nil {
		t.Fatal(err)
	}
	db, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	want := "Email privacy@acme.example became undeliverable (bounce, 2026-01-02) - cleared, needs a working address."
	if a := db.FindByID("acme"); a.Email != "" || a.Notes != want {
		t.Errorf("dead address not cleared: %+v", a)
	}

	publish("privacy@acme.example", "Now EU only.")
	db, _ = Load("")
	if a := db.FindByID("acme"); a.Email != "" || a.Notes != "Now EU only. "+want {
		t.Errorf("published notes must still update: %+v", a)
	}

	publish("dpo@acme.example", "")
	db, _ = Load("")
	if a := db.FindByID("acme"); a.Email != "dpo@acme.example" {
		t.Errorf("a corrected published address must apply: %+v", a)
	}
}

// cleanup-bounces used to save the whole cleared entry to brokers.local.yaml.
// Load turns those copies into dead addresses and leaves anything the user
// wrote or edited alone.
func TestLoadMigratesCopiesMadeByCleanupBounces(t *testing.T) {
	testenv.SetHome(t, t.TempDir())
	list := UserBrokersPath()
	if err := os.MkdirAll(filepath.Dir(list), 0o700); err != nil {
		t.Fatal(err)
	}
	published := &BrokerDatabase{Brokers: []Broker{
		{ID: "acme", Name: "Acme", Email: "privacy@acme.example", Region: "eu", Notes: "Old note."},
		{ID: "globex", Name: "Globex", Email: "privacy@globex.example", Region: "eu"},
	}}
	if err := published.Save(list); err != nil {
		t.Fatal(err)
	}
	pinned := func(id string) Broker {
		db, _ := LoadFromFile(list)
		b := db.FindByID(id)
		markUnreachable(b, "Undelivered Mail Returned to Sender", "2026-03-04")
		return *b
	}
	acme := pinned("acme") // untouched copy: migrated
	globex := pinned("globex")
	globex.Category = "marketing" // edited by the user: kept
	mine := Broker{ID: "corner", Name: "Corner", Region: "eu"}
	for _, b := range []Broker{acme, globex, mine} {
		if err := SaveLocal(b); err != nil {
			t.Fatal(err)
		}
	}
	// the list then moves on: acme gets a new address
	published.Brokers[0].Email = "dpo@acme.example"
	if err := published.Save(list); err != nil {
		t.Fatal(err)
	}

	db, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	if a := db.FindByID("acme"); a.Email != "dpo@acme.example" || a.Notes != "Old note." {
		t.Errorf("acme must follow the published entry again: %+v", a)
	}
	if g := db.FindByID("globex"); g.Category != "marketing" || g.Email != "" {
		t.Errorf("an edited local entry must win as before: %+v", g)
	}
	local, _ := LoadLocal()
	if len(local.Brokers) != 2 || local.FindByID("acme") != nil {
		t.Errorf("local after migration = %+v", local.Brokers)
	}
	dead, _ := LoadDeadEmails()
	if len(dead) != 1 || dead[0] != (DeadEmail{Email: "privacy@acme.example", Reason: "Undelivered Mail Returned to Sender", Date: "2026-03-04"}) {
		t.Errorf("dead = %+v", dead)
	}

	// the old address stays dead should the list ever go back to it
	published.Brokers[0].Email = "privacy@acme.example"
	if err := published.Save(list); err != nil {
		t.Fatal(err)
	}
	db, _ = Load("")
	if a := db.FindByID("acme"); a.Email != "" || a.Notes != acme.Notes {
		t.Errorf("acme after reverting = %+v, want notes %q", a, acme.Notes)
	}
}

// Every entry of the shipped list, cleared the old way, is recognised as a
// copy: the comparison must survive the YAML round trip for all their fields.
func TestEveryShippedEntryMigrates(t *testing.T) {
	testenv.SetHome(t, t.TempDir())
	shipped, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	var copies BrokerDatabase
	addresses := map[string]bool{} // a few brokers share one
	for _, b := range shipped.Brokers {
		if b.Email != "" {
			addresses[strings.ToLower(b.Email)] = true
			markUnreachable(&b, "bounce", "2026-03-04")
			copies.Brokers = append(copies.Brokers, b)
		}
	}
	if err := os.MkdirAll(filepath.Dir(LocalPath()), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := copies.Save(LocalPath()); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(""); err != nil {
		t.Fatal(err)
	}
	local, _ := LoadLocal()
	dead, _ := LoadDeadEmails()
	if len(local.Brokers) != 0 || len(dead) != len(addresses) {
		t.Errorf("%d copies left, %d of %d addresses recorded", len(local.Brokers), len(dead), len(addresses))
	}
}

// Concurrent adds (cleanup-bounces and serve) must not lose entries.
func TestAddDeadEmailsConcurrent(t *testing.T) {
	testenv.SetHome(t, t.TempDir())
	const n = 20
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := AddDeadEmails(DeadEmail{Email: fmt.Sprintf("a%d@x.example", i)}); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	got, err := LoadDeadEmails()
	if err != nil || len(got) != n {
		t.Fatalf("got %d entries, err %v; want %d", len(got), err, n)
	}
}
