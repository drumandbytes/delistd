// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"fmt"

	"github.com/drumandbytes/delistd/internal/config"
)

// printLawNotice tells a profile in a country with its own law template that
// requests no longer cite GDPR, and how to go back.
func printLawNotice(cfg *config.Config, p config.NamedProfile) {
	if t := cfg.RequestTemplate(p.Country); t != "gdpr" && t == config.LocalLawTemplate(p.Country) {
		fmt.Printf("ℹ️  Your profile is in %s, so requests use the %q template written for your country's law (not reviewed by a local lawyer).\n   To keep the GDPR letter, set options.no_local_law: true in the config.\n\n", p.Country, t)
	}
}
