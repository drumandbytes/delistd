// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package config

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func writeCfg(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

const oneProfile = "profiles:\n  - id: default\n    first_name: A\n    last_name: B\n    email: a@b.co\n    country: "

func TestLoadRefuses1xFormat(t *testing.T) {
	orig := "profile:\n  first_name: Old\n  last_name: Style\n  email: o@s.co\n  country: UK\nemail:\n  smtp:\n    password: hunter2\n"
	for name, load := range map[string]func(string) (*Config, error){"Load": Load, "LoadWithoutPasswords": LoadWithoutPasswords} {
		p := writeCfg(t, orig)
		if _, err := load(p); !errors.Is(err, ErrOldFormat) || !strings.Contains(err.Error(), "upgrading-to-4.0.md") {
			t.Errorf("%s: err = %v", name, err)
		}
		if now, _ := os.ReadFile(p); string(now) != orig {
			t.Errorf("%s changed a config it refused:\n%s", name, now)
		}
	}
}

func TestLoadIgnoresOldProfileBlockWhenProfilesExist(t *testing.T) {
	p := writeCfg(t, "profile:\n  first_name: Old\nprofiles:\n  - id: me\n    first_name: New\n    last_name: X\n    email: n@x.co\n")
	cfg, err := Load(p)
	if err != nil || len(cfg.Profiles) != 1 || cfg.Profiles[0].FirstName != "New" {
		t.Fatalf("load = %+v, %v", cfg, err)
	}
}

func TestLoadReadsCountryNamesWithoutRewriting(t *testing.T) {
	for in, want := range map[string]string{"Germany": "DE", "UK": "GB", "DE": "DE", "Atlantis": "Atlantis"} {
		p := writeCfg(t, oneProfile+in+"\n")
		cfg, err := Load(p)
		if err != nil {
			t.Fatal(err)
		}
		if got := cfg.Profiles[0].Country; got != want {
			t.Errorf("country %q loads as %q, want %q", in, got, want)
		}
		if now, _ := os.ReadFile(p); string(now) != oneProfile+in+"\n" {
			t.Errorf("%q: loading rewrote the file:\n%s", in, now)
		}
		if _, err := os.Stat(p + ".bak"); err == nil {
			t.Errorf("%q: nothing was rewritten, so no backup expected", in)
		}
	}
}

const plainPassword = oneProfile + "DE\nemail:\n  smtp:\n    password: hunter2\n"

// A failed backup or rewrite must not lose the password in memory or block loading.
func TestLoadSurvivesFailedPasswordEncryption(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("needs POSIX permissions and a non-root user")
	}
	p := writeCfg(t, plainPassword)
	dir := filepath.Dir(p)
	if err := os.Chmod(dir, 0o500); err != nil { //nolint:gosec // test fixture
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) }) //nolint:gosec // test fixture
	cfg, err := Load(p)
	if err != nil || cfg.Email.SMTP.Password != "hunter2" {
		t.Fatalf("load = %v, %v", cfg, err)
	}
	if got, _ := os.ReadFile(p); string(got) != plainPassword {
		t.Error("config must be left untouched when the backup can't be written")
	}
}

func TestLoadKeepsAnExistingBackup(t *testing.T) {
	p := writeCfg(t, plainPassword)
	if err := os.WriteFile(p+".bak", []byte("mine"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(p); err != nil {
		t.Fatal(err)
	}
	if bak, _ := os.ReadFile(p + ".bak"); string(bak) != "mine" {
		t.Errorf("backup overwritten: %q", bak)
	}
	if now, _ := os.ReadFile(p); strings.Contains(string(now), "hunter2") {
		t.Errorf("password still in plain text:\n%s", now)
	}
}

// Load is called under config.Lock (Update, token rotation): it must not wait
// for that lock, and must leave the file for a later Load to encrypt.
func TestLoadSkipsEncryptingWhileLockHeld(t *testing.T) {
	p := writeCfg(t, plainPassword)
	release, err := Lock(p)
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(p) // would deadlock for lockTimeout if it took the lock
	release()
	if err != nil || cfg.Email.SMTP.Password != "hunter2" {
		t.Fatalf("load = %v, %v", cfg, err)
	}
	if now, _ := os.ReadFile(p); string(now) != plainPassword {
		t.Errorf("file rewritten while the lock was held:\n%s", now)
	}
	if _, err := Load(p); err != nil {
		t.Fatal(err)
	}
	if now, _ := os.ReadFile(p); strings.Contains(string(now), "hunter2") {
		t.Errorf("the next Load did not encrypt:\n%s", now)
	}
}

func TestLoadWithoutPasswordsDoesNotRewrite(t *testing.T) {
	p := writeCfg(t, plainPassword)
	if _, err := LoadWithoutPasswords(p); err != nil {
		t.Fatal(err)
	}
	if now, _ := os.ReadFile(p); string(now) != plainPassword {
		t.Errorf("read-only load rewrote the file:\n%s", now)
	}
}
