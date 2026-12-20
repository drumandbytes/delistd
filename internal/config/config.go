// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package config

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/drumandbytes/delistd/internal/datadir"
	"github.com/drumandbytes/delistd/internal/deprecate"
	"github.com/drumandbytes/delistd/internal/fsutil"
)

const (
	// DefaultRateLimitMs is the pause between emails.
	DefaultRateLimitMs = 2000
	// DefaultDailySendLimit stays under Gmail's ~500/day for a regular account,
	// leaving room for the other mail sent that day.
	DefaultDailySendLimit = 450

	defaultBrowserTimeoutSec = 30
)

// Config is the contents of config.yaml.
type Config struct {
	// Profiles are the people requests are sent for. They share the brokers,
	// the mail account and the options; history is kept per profile.
	Profiles []NamedProfile `yaml:"profiles,omitempty"`
	// PassphraseProtected means the mail passwords are encrypted with a
	// passphrase on top of the machine binding (secret.go). Set by `delistd
	// passphrase set`.
	PassphraseProtected bool        `yaml:"passphrase_protected,omitempty"`
	Email               EmailConfig `yaml:"email"`              // shared SMTP account
	Options             Options     `yaml:"options"`            // sending and selection
	Inbox               InboxConfig `yaml:"inbox,omitempty"`    // shared IMAP account
	Pipeline            Pipeline    `yaml:"pipeline,omitempty"` // browser automation
	Schedule            Schedule    `yaml:"schedule,omitempty"` // in-app scheduler
	Social              SocialPrefs `yaml:"social,omitempty"`   // account deletion checklist
}

// DefaultConfigPath is ~/.delistd/config.yaml (or the legacy directory), or a
// bare config.yaml when there is no home directory.
func DefaultConfigPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "config.yaml"
	}
	return filepath.Join(datadir.Of(home), "config.yaml")
}

// tightenPermissions makes a config other users can read owner-only (it holds
// mail passwords), and says so; if that fails it only warns.
func tightenPermissions(path string) {
	err := checkFilePermissions(path)
	if err == nil || errors.Is(err, fs.ErrNotExist) {
		return
	}
	if chmodErr := os.Chmod(path, 0o600); chmodErr != nil {
		fmt.Fprintf(os.Stderr, "WARNING: %v (could not fix it: %v)\n", err, chmodErr)
		return
	}
	fmt.Fprintf(os.Stderr, "NOTE: %v; changed it to 0600\n", err)
}

func checkFilePermissions(path string) error {
	if runtime.GOOS == "windows" {
		return nil
	}
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if perm := info.Mode().Perm(); perm&0o077 != 0 {
		return fmt.Errorf("config file %s has insecure permissions %04o; should be 0600", path, perm)
	}
	return nil
}

// Load reads and decrypts the config at path, fills the defaults and upgrades
// a 1.x file in place (migrate.go).
func Load(path string) (*Config, error) { return load(path, true) }

// LoadWithoutPasswords is Load for commands that never log in to a mail
// server (status, pipeline, export, draft, dry runs). Stored passwords stay
// encrypted, so it skips the machine-ID lookup (an ioreg subprocess on macOS)
// that decrypting them costs. Anything that connects to SMTP or IMAP must use
// Load: an encrypted value is not a usable password. Save round-trips such a
// config unchanged.
func LoadWithoutPasswords(path string) (*Config, error) { return load(path, false) }

func load(path string, decrypt bool) (*Config, error) {
	tightenPermissions(path)

	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}
	var cfg Config
	if err := yaml.Unmarshal(raw, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	cfg.applyDefaults()
	plaintext, legacyKey := cfg.decryptPasswords(decrypt)
	saved := migrateFrom1x(path, raw, &cfg, plaintext, decrypt)
	if legacyKey && !saved && !reencryptLegacy(path, raw, &cfg) {
		deprecate.Warn(os.Stderr, "legacy-key", deprecate.LegacyKey)
	}
	if deprecate.GlobalWithOthers(cfg.Options.Regions) {
		deprecate.Warn(os.Stderr, "global-regions", deprecate.GlobalRegions)
	}
	cfg.applyInboxDefaults()
	return &cfg, nil
}

// applyDefaults fills only genuinely missing fields; an explicit value wins.
// The template default is gdpr because the tool is aimed at EU use
// (EU-NOTES.md). BrowserHeadless stays nil when unset: Pipeline.Headless
// supplies true without overwriting an explicit false.
func (c *Config) applyDefaults() {
	if c.Options.Template == "" {
		c.Options.Template = "gdpr"
	}
	if c.Options.RateLimitMs == 0 {
		c.Options.RateLimitMs = DefaultRateLimitMs
	}
	if c.Options.DailySendLimit == 0 {
		c.Options.DailySendLimit = DefaultDailySendLimit
	}
	if c.Pipeline.BrowserTimeoutSec == 0 {
		c.Pipeline.BrowserTimeoutSec = defaultBrowserTimeoutSec
	}
}

// decryptPasswords turns each stored password into plaintext in memory (when
// decrypt is set; one that can't be decrypted stays encrypted) and reports whether any was stored unencrypted (a legacy
// file, to be re-saved encrypted) or any was sealed with the pre-rename key. Passphrase-protected values stay as they
// are until Reveal.
func (c *Config) decryptPasswords(decrypt bool) (foundPlaintext, foundLegacyKey bool) {
	c.eachSecret(func(p *string) {
		switch {
		case *p != "" && !isEncrypted(*p):
			foundPlaintext = true
		case !decrypt, strings.HasPrefix(*p, secretPrefixV2):
		default:
			plain, legacy, err := decryptSecretFlag(*p)
			foundLegacyKey = foundLegacyKey || legacy
			if err != nil {
				// keep the ciphertext: blanking it would let the next Save
				// erase the password for good (say the machine ID read failed
				// this once). Reveal refuses it, so it is never sent as-is.
				fmt.Fprintf(os.Stderr, "WARNING: %v; re-enter it with `delistd init` or in Settings\n", err)
				return
			}
			*p = plain
		}
	})
	return foundPlaintext, foundLegacyKey
}

// applyInboxDefaults fills the server settings of the shared inbox and of each
// profile's own one.
func (c *Config) applyInboxDefaults() {
	ApplyInboxDefaults(&c.Inbox)
	for _, p := range c.Profiles {
		if p.Mail != nil && p.Mail.Inbox != nil {
			ApplyInboxDefaults(p.Mail.Inbox)
		}
	}
}

// Save encrypts the passwords and writes the config atomically with 0600.
func Save(path string, cfg *Config) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	out := cfg.Clone() // cfg may be the live config others are reading
	protect := func(p *string) error {
		if *p != "" && !isEncrypted(*p) {
			if err := checkMachineID(); err != nil {
				return err
			}
		}
		if out.PassphraseProtected && *p != "" && !isEncrypted(*p) {
			pass, err := passphrase()
			if err != nil {
				return err
			}
			*p = encryptV2(*p, pass)
			return nil
		}
		*p = encryptSecret(*p)
		return nil
	}
	if err := out.secretFields(protect); err != nil {
		return fmt.Errorf("failed to protect passwords: %w", err)
	}
	doc, err := yaml.Marshal(out)
	if err != nil {
		return fmt.Errorf("failed to serialize config: %w", err)
	}
	return fsutil.WriteFileAtomic(path, doc, 0o600)
}

// lockTimeout bounds the wait for another process's config write.
const lockTimeout = 10 * time.Second

// Lock takes the cross-process lock on the config at path (config.lock next to
// config.yaml), so `serve`, a scheduled `auto` run and CLI commands don't
// lose each other's writes. Hold it across Load, modify, Save; it is not
// reentrant, even within one process.
func Lock(path string) (release func(), err error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, fmt.Errorf("failed to create config directory: %w", err)
	}
	return fsutil.Lock(lockPath(path), lockTimeout)
}

func lockPath(path string) string { return strings.TrimSuffix(path, filepath.Ext(path)) + ".lock" }

// Update re-reads the config at path under Lock, applies fn and saves it.
func Update(path string, fn func(*Config) error) error {
	release, err := Lock(path)
	if err != nil {
		return err
	}
	defer release()
	cfg, err := Load(path)
	if err != nil {
		return err
	}
	if err := fn(cfg); err != nil {
		return err
	}
	return Save(path, cfg)
}

// Validate checks every profile and, unless sending is manual, the shared
// email account.
func (c *Config) Validate() error {
	if err := c.Options.CheckEnglishCopy(); err != nil {
		return err
	}
	manual := c.IsManualSend()
	seen := map[string]bool{}
	for _, np := range c.GetProfiles() {
		if np.ID == "" {
			return fmt.Errorf("profiles: every profile needs an id")
		}
		key := strings.ToLower(np.ID)
		if seen[key] {
			return fmt.Errorf("profiles: duplicate profile id %q", np.ID)
		}
		seen[key] = true

		switch {
		case np.FirstName == "" || np.LastName == "":
			return fmt.Errorf("profile %q: first_name and last_name are required", np.ID)
		case np.Email == "":
			return fmt.Errorf("profile %q: email is required", np.ID)
		}
		if !manual && np.Mail != nil && np.Mail.Email != nil {
			if err := validateEmailConfig(*np.Mail.Email); err != nil {
				return fmt.Errorf("profile %q: mail.email: %w", np.ID, err)
			}
		}
	}
	if manual {
		return nil // nothing is sent, so no mail account is needed
	}
	return validateEmailConfig(c.Email)
}

// reencryptLegacy re-saves a config whose passwords opened only with the
// pre-rename key, so they are sealed under the current one. It reports whether
// that happened; a read-only, busy, changed or passphrase-protected config is
// left alone.
func reencryptLegacy(path string, orig []byte, cfg *Config) bool {
	if cfg.PassphraseProtected {
		return false
	}
	f, err := os.OpenFile(path, os.O_WRONLY, 0)
	if err != nil {
		return false
	}
	_ = f.Close()
	release, ok, err := fsutil.TryLock(lockPath(path))
	if err != nil || !ok {
		return false
	}
	defer release()
	if cur, err := os.ReadFile(path); err != nil || !bytes.Equal(cur, orig) {
		return false
	}
	return Save(path, cfg) == nil
}
