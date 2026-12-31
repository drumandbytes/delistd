// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/drumandbytes/delistd/data"
	"github.com/drumandbytes/delistd/internal/dataset"
)

// keyCmd prints the key the way kp-env does.
func keyCmd(t *testing.T, k ed25519.PrivateKey) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "key")
	if err := os.WriteFile(p, []byte("export DELISTD_DATA_KEY="+base64.StdEncoding.EncodeToString(k.Seed())+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return "cat " + p
}

func TestSign(t *testing.T) {
	for _, tool := range []string{"git", "cat"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip("no " + tool)
		}
	}
	pub, key, _ := ed25519.GenerateKey(nil)
	backup, backupKey, _ := ed25519.GenerateKey(nil)
	_, stranger, _ := ed25519.GenerateKey(nil)
	t.Cleanup(dataset.SetTrustedKeys(pub, backup))

	repo := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		if out, err := exec.Command("git", append([]string{"-C", repo, "-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false", "-c", "core.autocrlf=false"}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	commit := func(brokers []byte) {
		t.Helper()
		_ = os.MkdirAll(filepath.Join(repo, "data"), 0o700)
		for name, b := range map[string][]byte{"brokers.yaml": brokers, "brokers-verified.yaml": data.BrokersVerifiedYAML, "social.yaml": data.SocialYAML, "authorities.yaml": data.AuthoritiesYAML} {
			if err := os.WriteFile(filepath.Join(repo, "data", name), b, 0o600); err != nil {
				t.Fatal(err)
			}
		}
		git("add", ".")
		git("commit", "-qm", "data")
	}
	git("init", "-q")
	commit(data.BrokersYAML)

	published := t.TempDir()
	srv := httptest.NewServer(http.FileServer(http.Dir(published)))
	defer srv.Close()

	now := time.Date(2027, 3, 1, 9, 0, 0, 0, time.UTC)
	sign := func(answer string, k ed25519.PrivateKey, revoke string) (string, error) {
		now = now.Add(time.Hour)
		var out bytes.Buffer
		o := options{dir: repo, ref: "HEAD", keyCmd: keyCmd(t, k), base: srv.URL + "/", outDir: published, revoke: revoke,
			in: strings.NewReader(answer), out: &out, now: func() time.Time { return now }}
		err := o.sign(context.Background())
		return out.String(), err
	}
	latest := func() dataset.Manifest {
		t.Helper()
		m, _, err := dataset.Client{HTTP: srv.Client(), Base: srv.URL}.Latest(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		return m
	}

	if _, err := sign("\n", key, ""); err == nil || !strings.Contains(err.Error(), "not signed") {
		t.Errorf("no answer: %v", err)
	}
	if _, err := sign("y\n", stranger, ""); err == nil || !strings.Contains(err.Error(), "does not verify") {
		t.Errorf("unknown key: %v", err)
	}
	if left, _ := os.ReadDir(published); len(left) != 0 {
		t.Fatalf("refused runs wrote %v", left)
	}
	if out, err := sign("y\n", key, ""); err != nil || !strings.Contains(out, "No earlier release") {
		t.Fatalf("first release: %v\n%s", err, out)
	}
	first := latest()
	if out, err := sign("y\n", key, ""); err != nil || !strings.Contains(out, "Nothing to release") {
		t.Errorf("unchanged: %v\n%s", err, out)
	}

	commit(append(bytes.Clone(data.BrokersYAML), []byte("    - {id: brand-new, name: Brand New, email: privacy@new.example, region: eu}\n")...))
	out, err := sign("y\n", key, "")
	if err != nil || !strings.Contains(out, "that changed (1)") || !strings.Contains(out, "email=privacy@new.example") {
		t.Fatalf("second release: %v\n%s", err, out)
	}
	if m := latest(); !m.IssuedAt.After(first.IssuedAt) || m.SourceCommit == first.SourceCommit {
		t.Errorf("latest = %+v", m)
	}

	id := dataset.KeyID(pub)
	if _, err := sign("y\n", key, id); err == nil || !strings.Contains(err.Error(), "only the backup key") {
		t.Errorf("active key revoking: %v", err)
	}
	if out, err := sign("y\n", backupKey, id); err != nil || !strings.Contains(out, "REVOKES: "+id) || len(latest().RevokedKeys) != 1 {
		t.Errorf("backup key revoking: %v\n%s", err, out)
	}

	commit([]byte("brokers: []\n"))
	if _, err := sign("y\n", key, ""); err == nil || !strings.Contains(err.Error(), "truncated") {
		t.Errorf("broken list: %v", err)
	}
}

func TestKeygenAndCheckKey(t *testing.T) {
	if _, err := exec.LookPath("cat"); err != nil {
		t.Skip("no cat")
	}
	var priv, pub bytes.Buffer
	if err := run([]string{"keygen"}, nil, &priv, &pub); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(pub.String(), priv.String()) {
		t.Error("the private key was shown")
	}
	k, err := dataset.ParsePublicKey(strings.Fields(pub.String())[2])
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(t.TempDir(), "key")
	_ = os.WriteFile(p, priv.Bytes(), 0o600)
	var out bytes.Buffer
	args := []string{"check-key", "--key-cmd", "cat " + p}
	if err := run(args, nil, &out, &out); err == nil {
		t.Error("an unknown key passed")
	}
	t.Cleanup(dataset.SetTrustedKeys(k))
	if err := run(args, nil, &out, &out); err != nil || !strings.Contains(out.String(), "is trusted") {
		t.Errorf("check-key: %v %s", err, out.String())
	}
	for _, bad := range [][]string{nil, {"nope"}, {"sign", "--nope"}, {"check-key", "--key-cmd", " "}, {"check-key", "--key-cmd", "cat /nonexistent"}} {
		if err := run(bad, strings.NewReader(""), &out, &out); err == nil {
			t.Errorf("run(%v) succeeded", bad)
		}
	}
}

// The last release comes through gh, which can read a private repository.
func TestLatestThroughGh(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses a shell script as gh")
	}
	pub, key, _ := ed25519.GenerateKey(nil)
	t.Cleanup(dataset.SetTrustedKeys(pub))
	f := dataset.Files{Brokers: data.BrokersYAML, BrokersVerified: data.BrokersVerifiedYAML, Social: data.SocialYAML, Authorities: data.AuthoritiesYAML}
	manifest, bundle, err := dataset.Build(f, dataset.Manifest{IssuedAt: time.Now().UTC().Truncate(time.Second)}, key)
	if err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	for name, b := range map[string][]byte{dataset.ManifestName: manifest, dataset.BundleName: bundle} {
		if err := os.WriteFile(filepath.Join(bin, name), b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	gh := func(list string) {
		script := "#!/bin/sh\nif [ \"$2\" = list ]; then " + list + "; exit; fi\nwhile [ \"$1\" != --dir ]; do shift; done\ncp " + bin + "/manifest.json " + bin + "/bundle.json.gz \"$2\"\n"
		if err := os.WriteFile(filepath.Join(bin, "gh"), []byte(script), 0o700); err != nil { //nolint:gosec // a test script must be executable
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	o := options{repo: "x/y", now: time.Now}

	gh("true")
	if _, _, err := o.latest(context.Background()); !errors.Is(err, dataset.ErrNoRelease) {
		t.Errorf("empty repository: %v", err)
	}
	gh("false")
	if _, _, err := o.latest(context.Background()); err == nil || errors.Is(err, dataset.ErrNoRelease) {
		t.Errorf("a failing gh must not look like an empty repository: %v", err)
	}
	gh("echo data-1")
	if _, got, err := o.latest(context.Background()); err != nil || got.Hash() != f.Hash() {
		t.Errorf("latest: %v", err)
	}

	// pending compares that release with a commit
	repo := t.TempDir()
	_ = os.MkdirAll(filepath.Join(repo, "data"), 0o700)
	commit := func(brokers []byte) string {
		t.Helper()
		for name, b := range map[string][]byte{"brokers.yaml": brokers, "brokers-verified.yaml": f.BrokersVerified, "social.yaml": f.Social, "authorities.yaml": f.Authorities} {
			if err := os.WriteFile(filepath.Join(repo, "data", name), b, 0o600); err != nil {
				t.Fatal(err)
			}
		}
		for _, args := range [][]string{{"init", "-q"}, {"add", "."}, {"commit", "-qm", "data"}} {
			if out, err := exec.Command("git", append([]string{"-C", repo, "-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false", "-c", "core.autocrlf=false"}, args...)...).CombinedOutput(); err != nil {
				t.Fatalf("git %v: %v\n%s", args, err, out)
			}
		}
		var out bytes.Buffer
		o.dir, o.ref, o.out = repo, "HEAD", &out
		if err := o.pending(context.Background()); err != nil {
			t.Fatal(err)
		}
		return out.String()
	}
	if out := commit(f.Brokers); out != "" {
		t.Errorf("up to date, but pending printed %q", out)
	}
	out := commit(append(bytes.Clone(f.Brokers), []byte("    - {id: brand-new, name: Brand New, email: privacy@new.example, region: eu}\n")...))
	if !strings.Contains(out, "(1, 1 of them") || !strings.Contains(out, "privacy@new.example") {
		t.Errorf("pending = %q", out)
	}
	var many bytes.Buffer
	for i := range 20 {
		fmt.Fprintf(&many, "    - {id: long%d, name: Long, email: l@new.example, region: eu, opt_out_url: \"https://new.example/%s\"}\n", i, strings.Repeat("x", 10_000))
	}
	out = commit(append(bytes.Clone(f.Brokers), many.Bytes()...))
	if len(out) > 65_536 || !strings.Contains(out, "and 15 more") {
		t.Errorf("%d bytes for a GitHub issue, ends %q", len(out), out[max(0, len(out)-40):])
	}
}
