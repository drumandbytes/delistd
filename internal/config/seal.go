// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package config

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"

	"github.com/drumandbytes/delistd/internal/country"
	"github.com/drumandbytes/delistd/internal/fsutil"
)

// maskPasswords blanks every non-empty password: value in a config document, so
// the backup never keeps a password in plain text. A document without any
// comes back byte for byte; one it can't parse yields nothing rather than risk
// keeping a password.
func maskPasswords(doc []byte) []byte {
	var root yaml.Node
	if err := yaml.Unmarshal(doc, &root); err != nil {
		return nil
	}
	masked := 0
	var walk func(n *yaml.Node)
	walk = func(n *yaml.Node) {
		if n.Kind == yaml.MappingNode {
			for i := 0; i+1 < len(n.Content); i += 2 {
				if v := n.Content[i+1]; n.Content[i].Value == "password" && v.Kind == yaml.ScalarNode && v.Value != "" {
					v.Value, v.Tag = "", "!!str"
					masked++
				}
			}
		}
		for _, c := range n.Content {
			walk(c)
		}
	}
	walk(&root)
	if masked == 0 {
		return doc
	}
	out, err := yaml.Marshal(&root)
	if err != nil {
		return nil
	}
	return out
}

// ErrOldFormat is a 1.x config: profile: at the top level instead of profiles:.
// 2.x and 3.x converted it on load.
var ErrOldFormat = errors.New("this config is in the 1.x format, which Delistd 4.0 no longer reads; run any Delistd 3.x command that sends or reads mail once to convert it, or see https://github.com/drumandbytes/delistd/blob/main/docs/upgrading-to-4.0.md")

// checkFormat refuses a 1.x config rather than loading it without its profile.
func checkFormat(raw []byte, cfg *Config) error {
	var old struct {
		Profile yaml.Node `yaml:"profile"`
	}
	if len(cfg.Profiles) == 0 && yaml.Unmarshal(raw, &old) == nil && old.Profile.Kind == yaml.MappingNode {
		return ErrOldFormat
	}
	return nil
}

// normalizeCountries turns a country name in a hand-written config into its
// ISO code, in memory. One that doesn't resolve is left alone and warned about.
func (c *Config) normalizeCountries() {
	for i := range c.Profiles {
		p := &c.Profiles[i]
		if p.Country == "" {
			continue
		}
		code, ok := country.Code(p.Country)
		if !ok {
			fmt.Fprintf(os.Stderr, "WARNING: profile %q: country %q isn't a known country; fix it with `delistd profile edit` (country-scoped brokers aren't filtered until then)\n", p.ID, p.Country)
			continue
		}
		p.Country = code
	}
}

// sealPlaintext rewrites a config that holds a password in plain text (written
// by hand) with the passwords encrypted. The original is kept as <path>.bak
// with its passwords blanked, unless that file exists.
//
// Load is also called by code that holds the config lock, and the lock is not
// reentrant, so a busy lock means "skip the write, the next Load retries",
// never a wait. Under the lock the file is re-read: if another process changed
// it since, this copy is stale.
func sealPlaintext(path string, orig []byte, cfg *Config) {
	release, ok, err := fsutil.TryLock(lockPath(path))
	if err != nil || !ok {
		return
	}
	defer release()
	if cur, err := os.ReadFile(path); err != nil || !bytes.Equal(cur, orig) {
		return
	}
	bak := path + ".bak"
	if _, err := os.Stat(bak); err != nil {
		masked := maskPasswords(orig)
		if masked == nil {
			fmt.Fprintf(os.Stderr, "WARNING: could not back up the config before encrypting its passwords; leaving it unchanged\n")
			return
		}
		if err := os.WriteFile(bak, masked, 0600); err != nil {
			fmt.Fprintf(os.Stderr, "WARNING: could not back up the config before encrypting its passwords: %v\n", err)
			return
		}
	}
	if err := Save(path, cfg); err != nil {
		fmt.Fprintf(os.Stderr, "WARNING: could not save the config with encrypted passwords: %v\n", err)
		return
	}
	fmt.Fprintf(os.Stderr, "Encrypted the passwords in %s. A copy of the original with the passwords blanked is in %s.\n", filepath.Base(path), filepath.Base(bak))
}
