// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package config

import (
	"slices"
	"strings"
)

// SocialPrefs are the choices about the account deletion checklist.
type SocialPrefs struct {
	// Enabled is nil until the person has been asked. A new setup sets it to
	// true, so only upgrades are asked. False hides the web UI's checklist tab
	// (the CLI command is always there).
	Enabled *bool `yaml:"enabled,omitempty"`
	// Categories limits the default views to these categories (lower-case);
	// empty means all of them. Search, --all and --category ignore it.
	Categories []string `yaml:"categories,omitempty"`
	// Email turns on writing and sending deletion emails from the checklist,
	// for the few services whose own page says to email a request. Off by default.
	Email bool `yaml:"email,omitempty"`
}

// Asked reports whether the person has answered yet.
func (p SocialPrefs) Asked() bool { return p.Enabled != nil }

// On is true unless the person turned the checklist off.
func (p SocialPrefs) On() bool { return p.Enabled == nil || *p.Enabled }

// ShowsCategory reports whether the default views include a category.
func (p SocialPrefs) ShowsCategory(category string) bool {
	return len(p.Categories) == 0 || slices.ContainsFunc(p.Categories, func(c string) bool { return strings.EqualFold(c, category) })
}
