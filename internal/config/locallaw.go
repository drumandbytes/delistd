// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package config

import "github.com/drumandbytes/delistd/internal/country"

// localLaw maps a profile country to the request template written for that
// country's own data-protection law.
var localLaw = map[string]string{"BR": "lgpd", "MX": "lfpdppp", "AR": "lpdp", "ZA": "popia", "GB": "ukgdpr"}

// LocalLawTemplate is the template written for country's own law ("" if none).
// country is an ISO code or an English name.
func LocalLawTemplate(c string) string {
	code, ok := country.Code(c)
	if !ok {
		return ""
	}
	return localLaw[code]
}

// RequestTemplate is the template to send for a profile in country: the
// configured one, except that the default gdpr becomes the country's own law
// template unless NoLocalLaw is set.
func (c *Config) RequestTemplate(country string) string {
	t := c.Options.Template
	if t == "" || t == "gdpr" {
		if l := LocalLawTemplate(country); l != "" && !c.Options.NoLocalLaw {
			return l
		}
		return "gdpr"
	}
	return t
}
