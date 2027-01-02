// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package dataset

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/drumandbytes/delistd/internal/testenv"
)

func newKey(t *testing.T) (ed25519.PublicKey, ed25519.PrivateKey) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	return pub, priv
}

var day = time.Date(2027, 3, 1, 9, 0, 0, 0, time.UTC)

// Nothing in this package looks inside the lists, so small ones will do.
func lists(note string) Files { return Files{Brokers: []byte("# " + note + "\n")} }

// Without keys `delistd update` refuses every release, so 4.0 must not ship
// without them. release-please bumps the manifest in the release PR.
func TestReleaseKeys(t *testing.T) {
	keys := builtInKeys()
	if len(keys) != len(releaseKeys) {
		t.Errorf("%d keys parsed, want %d", len(keys), len(releaseKeys))
	}
	raw, err := os.ReadFile("../../.release-please-manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	var version map[string]string
	if err := json.Unmarshal(raw, &version); err != nil {
		t.Fatal(err)
	}
	major, _, _ := strings.Cut(version["."], ".")
	if n, err := strconv.Atoi(major); err != nil || n >= 4 && (len(keys) < 2 || keys[0].Equal(keys[1])) {
		t.Errorf("version %q needs the active and the backup key in keys.go (docs/data-releases.md)", version["."])
	}
}

func TestVerify(t *testing.T) {
	active, activeKey := newKey(t)
	backup, backupKey := newKey(t)
	_, stranger := newKey(t)
	trusted := []ed25519.PublicKey{active, backup}
	build := func(m Manifest, k ...ed25519.PrivateKey) []byte {
		if m.IssuedAt.IsZero() {
			m.IssuedAt = day
		}
		raw, _, err := Build(lists("x"), m, k...)
		if err != nil {
			t.Fatal(err)
		}
		return raw
	}
	tampered := func() []byte {
		var env envelope
		_ = json.Unmarshal(build(Manifest{}, activeKey), &env)
		env.Payload = bytes.Replace(env.Payload, []byte("2027"), []byte("2028"), 1)
		b, _ := json.Marshal(env)
		return b
	}()
	// a valid signature over the payload alone must not pass as a release
	noContext := func() []byte {
		var env envelope
		_ = json.Unmarshal(build(Manifest{}, activeKey), &env)
		env.Signatures[0].Sig = ed25519.Sign(activeKey, env.Payload)
		b, _ := json.Marshal(env)
		return b
	}()
	newer := func() []byte {
		payload := []byte(`{"schema":2}`)
		b, _ := json.Marshal(envelope{payload, []signature{{KeyID(active), ed25519.Sign(activeKey, signed(payload))}}})
		return b
	}()

	for name, c := range map[string]struct {
		raw     []byte
		revoked []string
		signer  string
		err     error
	}{
		"active key":           {raw: build(Manifest{}, activeKey), signer: KeyID(active)},
		"backup key":           {raw: build(Manifest{}, backupKey), signer: KeyID(backup)},
		"stranger":             {raw: build(Manifest{}, stranger), err: ErrSignature},
		"unsigned":             {raw: build(Manifest{}), err: ErrSignature},
		"tampered":             {raw: tampered, err: ErrSignature},
		"without the context":  {raw: noContext, err: ErrSignature},
		"revoked key":          {raw: build(Manifest{}, activeKey), revoked: []string{KeyID(active)}, err: ErrSignature},
		"revoked plus good":    {raw: build(Manifest{}, activeKey, backupKey), revoked: []string{KeyID(active)}, signer: KeyID(backup)},
		"newer release format": {raw: newer, signer: KeyID(active), err: ErrNewerFormat},
	} {
		if _, signer, err := Verify(c.raw, trusted, c.revoked); !errors.Is(err, c.err) || signer != c.signer {
			t.Errorf("%s: signer %q, err %v; want %q, %v", name, signer, err, c.signer, c.err)
		}
	}
	if _, _, err := Verify(build(Manifest{}, activeKey), nil, nil); !errors.Is(err, ErrNoKeys) {
		t.Errorf("no keys: %v", err)
	}

	// only the backup outranks another key
	both := []string{KeyID(active), KeyID(backup)}
	for name, c := range map[string]struct {
		key  ed25519.PrivateKey
		want int
	}{"thief with the active key": {activeKey, 0}, "backup": {backupKey, 1}} {
		m, _, err := Verify(build(Manifest{RevokedKeys: both}, c.key), trusted, nil)
		if err != nil || len(m.RevokedKeys) != c.want {
			t.Errorf("%s: revoked %v, %v; want %d", name, m.RevokedKeys, err, c.want)
		}
	}
}

func TestOpenRejectsOtherContent(t *testing.T) {
	pub, key := newKey(t)
	raw, bundle, err := Build(lists("a"), Manifest{IssuedAt: day}, key)
	if err != nil {
		t.Fatal(err)
	}
	m, _, err := Verify(raw, []ed25519.PublicKey{pub}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if f, err := m.Open(bundle); err != nil || f.Hash() != lists("a").Hash() {
		t.Errorf("own bundle: %v", err)
	}
	_, other, _ := Build(lists("b"), Manifest{IssuedAt: day}, key)
	for name, b := range map[string][]byte{
		"another release": other, "truncated": bundle[:len(bundle)/2], "not gzip": []byte("x"), "too large": make([]byte, maxBundle+1),
	} {
		if _, err := m.Open(b); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

// server publishes one release at a time.
type server struct{ manifest, bundle []byte }

func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if len(r.Cookies()) > 0 || r.ContentLength > 0 || r.UserAgent() != "delistd-update-brokers" {
		http.Error(w, "the request says something about the user", http.StatusTeapot)
		return
	}
	switch strings.TrimPrefix(r.URL.Path, "/") {
	case ManifestName:
		_, _ = w.Write(s.manifest)
	case BundleName:
		_, _ = w.Write(s.bundle)
	}
}

func TestCheckAndSave(t *testing.T) {
	testenv.SetHome(t, t.TempDir())
	active, activeKey := newKey(t)
	backup, backupKey := newKey(t)
	t.Cleanup(SetTrustedKeys(active, backup))
	s := &server{}
	srv := httptest.NewServer(s)
	defer srv.Close()
	now := day.AddDate(0, 0, 10)
	c := Client{HTTP: srv.Client(), Base: srv.URL + "/", BuiltIn: day.Add(-time.Hour), Now: func() time.Time { return now }}
	ctx := context.Background()

	publish := func(f Files, m Manifest, k ed25519.PrivateKey) {
		t.Helper()
		var err error
		if s.manifest, s.bundle, err = Build(f, m, k); err != nil {
			t.Fatal(err)
		}
	}
	install := func(what string) {
		t.Helper()
		p, err := c.Check(ctx)
		if err != nil || p == nil {
			t.Fatalf("%s: Check = %v, %v", what, p, err)
		}
		_, bundle, err := p.Fetch(ctx)
		if err != nil {
			t.Fatalf("%s: %v", what, err)
		}
		if err := p.Save(bundle); err != nil {
			t.Fatalf("%s: %v", what, err)
		}
	}
	refused := func(what, want string) {
		t.Helper()
		if p, err := c.Check(ctx); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, %v; want an error with %q", what, p, err, want)
		}
	}
	current := func(what string) {
		t.Helper()
		if p, err := c.Check(ctx); p != nil || err != nil {
			t.Errorf("%s: %v, %v; want nothing to do", what, p, err)
		}
	}

	if Current().Release != nil {
		t.Fatal("a fresh home has a release")
	}
	publish(embedded().Files, Manifest{IssuedAt: day}, activeKey)
	current("same lists as the built-in ones")
	publish(lists("old"), Manifest{IssuedAt: day.AddDate(-1, 0, 0)}, activeKey)
	current("older than the built-in lists")
	publish(lists("old"), Manifest{IssuedAt: day.Add(-2 * time.Hour)}, activeKey)
	current("released on the day of the build, but before it")

	parses := 0
	parsed := Parsed(func(f Files) int { parses++; return len(f.Brokers) })
	parsed()
	publish(lists("one"), Manifest{IssuedAt: day}, activeKey)
	install("first release")
	if got := Current(); got.Release == nil || got.Hash() != lists("one").Hash() || got != Current() {
		t.Error("the release is not in use")
	}
	if parsed(); parses != 2 || parsed() != len(lists("one").Brokers) || parses != 2 {
		t.Errorf("parsed %d times, want once per version", parses)
	}
	current("installed already")

	publish(lists("two"), Manifest{IssuedAt: day.Add(-time.Hour)}, activeKey)
	refused("rollback", "older release")
	publish(lists("two"), Manifest{IssuedAt: day}, activeKey)
	refused("same date, other lists", "different release")
	publish(lists("two"), Manifest{IssuedAt: now.Add(72 * time.Hour)}, activeKey)
	refused("future", "in the future")

	// a stolen active key dates its release ahead; the backup key still gets through
	publish(lists("evil"), Manifest{IssuedAt: now.Add(47 * time.Hour)}, activeKey)
	install("stolen key")
	publish(lists("fixed"), Manifest{IssuedAt: now, RevokedKeys: []string{KeyID(active)}}, backupKey)
	install("recovery")
	publish(lists("evil again"), Manifest{IssuedAt: now.Add(time.Hour)}, activeKey)
	refused("revoked key", ErrSignature.Error())
	if Current().Hash() != lists("fixed").Hash() {
		t.Error("the recovery release is not in use")
	}

	// a release with the lists already in use still moves the date on
	publish(lists("fixed"), Manifest{IssuedAt: now.Add(2 * time.Hour), RevokedKeys: []string{KeyID(active)}}, backupKey)
	current("same lists, newer date")
	publish(lists("between"), Manifest{IssuedAt: now.Add(time.Hour)}, backupKey)
	refused("older than one seen without installing", "older release")

	// tampering on disk falls back to the built-in lists
	raw, _ := os.ReadFile(Path())
	var sv saved
	_ = json.Unmarshal(raw, &sv)
	good := sv
	sv.Bundle = s.bundle
	write := func(sv saved) {
		t.Helper()
		b, _ := json.Marshal(sv)
		if err := os.WriteFile(Path(), append(b, '\n'), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(sv)
	if Current().Release != nil {
		t.Error("a tampered download is in use")
	}
	// an app upgrade brings other built-in lists
	good.Embedded = "another build"
	write(good)
	if Current().Release != nil {
		t.Error("an old download outlived the app upgrade")
	}
}

func TestLatest(t *testing.T) {
	pub, key := newKey(t)
	t.Cleanup(SetTrustedKeys(pub))
	s := &server{}
	srv := httptest.NewServer(s)
	defer srv.Close()
	s.manifest, s.bundle, _ = Build(lists("x"), Manifest{IssuedAt: day}, key)
	c := Client{HTTP: srv.Client(), Base: srv.URL}
	if m, f, err := c.Latest(context.Background()); err != nil || !m.IssuedAt.Equal(day) || f.Hash() != lists("x").Hash() {
		t.Errorf("Latest = %+v, %v", m, err)
	}
	missing := httptest.NewServer(http.NotFoundHandler())
	defer missing.Close()
	c.Base = missing.URL
	if _, _, err := c.Latest(context.Background()); !errors.Is(err, ErrNoRelease) {
		t.Errorf("nothing published: %v", err)
	}
}

func TestDiff(t *testing.T) {
	old := Files{
		Brokers:     []byte("brokers:\n  - {id: a, name: A, email: a@a.example, notes: hi, \"\\e[2Kx\": 1}\n  - {id: gone, name: Gone, email: g@g.example}\n"),
		Authorities: []byte("authorities:\n  - {code: LV, authority: DVI, website: https://dvi.example}\n"),
	}
	now := Files{
		Brokers:     []byte("brokers:\n  - {id: a, name: A, email: a@\u0430.example, notes: see https://x.example now, \"\\e[2Kx\": 2}\n  - {id: new, name: New, email: n@n.example, future_link: https://f.example}\n"),
		Authorities: []byte("authorities:\n  - {code: LV, authority: DVI, website: https://evil.example}\n"),
	}
	changes, err := Diff(old, now)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, c := range changes {
		s := c.String()
		if c.Route {
			s = "! " + s
		}
		got = append(got, s)
	}
	want := []string{
		`brokers/a "\x1b[2Kx": "1" -> "2"`,
		`! brokers/a email: "a@a.example" -> "a@\u0430.example"`,
		`brokers/a notes: "hi" -> "see https://x.example now"`,
		`! brokers/gone removed: "Gone email=g@g.example"`,
		`! brokers/new added: "New email=n@n.example future_link=https://f.example"`,
		`! authorities/LV website: "https://dvi.example" -> "https://evil.example"`,
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("got:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if same, err := Diff(now, now); err != nil || len(same) != 0 {
		t.Errorf("no change: %v, %v", same, err)
	}
}
