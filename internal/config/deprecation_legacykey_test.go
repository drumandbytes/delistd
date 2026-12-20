// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package config

import (
	"encoding/base64"
	"os"
	"runtime"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func legacySealed(plain string) string {
	gcm := legacyMachineKey()
	nonce := randomBytes(gcm.NonceSize())
	return secretPrefix + base64.StdEncoding.EncodeToString(gcm.Seal(nonce, nonce, []byte(plain), nil))
}

func TestLoadReencryptsLegacyKeyPassword(t *testing.T) {
	p := writeCfg(t, depProfile+"email:\n  smtp:\n    password: "+legacySealed("hunter2")+"\n")
	var cfg *Config
	out := stderrOf(t, func() {
		var err error
		if cfg, err = Load(p); err != nil {
			t.Fatal(err)
		}
	})
	if cfg.Email.SMTP.Password != "hunter2" {
		t.Fatalf("password = %q", cfg.Email.SMTP.Password)
	}
	if strings.Contains(out, "old Eraser key") {
		t.Errorf("re-encrypted, so no warning expected:\n%s", out)
	}
	saved, _ := os.ReadFile(p)
	var stored struct {
		Email struct{ SMTP struct{ Password string } }
	}
	_ = yaml.Unmarshal(saved, &stored)
	if _, legacy, err := decryptSecretFlag(stored.Email.SMTP.Password); err != nil || legacy {
		t.Errorf("saved value should open with the current key (legacy=%v err=%v)", legacy, err)
	}
	if _, err := os.Stat(p + ".1x.bak"); err == nil {
		t.Error("a key re-seal is not a 1.x migration; no backup expected")
	}
	// next load: nothing legacy left
	if out := stderrOf(t, func() { _, _ = Load(p) }); out != "" {
		t.Errorf("second load printed:\n%s", out)
	}
}

func TestLoadWarnsWhenLegacyKeyPasswordCannotBeResaved(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("file modes")
	}
	p := writeCfg(t, depProfile+"email:\n  smtp:\n    password: "+legacySealed("hunter2")+"\n")
	before, _ := os.ReadFile(p)
	if err := os.Chmod(p, 0o400); err != nil {
		t.Fatal(err)
	}
	var cfg *Config
	out := stderrOf(t, func() { cfg, _ = Load(p) })
	if cfg == nil || cfg.Email.SMTP.Password != "hunter2" {
		t.Fatal("password must still decrypt")
	}
	if !strings.Contains(out, "old Eraser key") {
		t.Errorf("read-only config should warn:\n%s", out)
	}
	if after, _ := os.ReadFile(p); string(after) != string(before) {
		t.Error("read-only config must be untouched")
	}
}

func TestLoadCurrentKeyPasswordDoesNotWarn(t *testing.T) {
	p := writeCfg(t, depProfile+"email:\n  smtp:\n    password: "+encryptSecret("hunter2")+"\n")
	if out := stderrOf(t, func() { _, _ = Load(p) }); out != "" {
		t.Errorf("current setup must be silent:\n%s", out)
	}
}
