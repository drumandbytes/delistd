// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package config

import "testing"

func TestSocialPrefs(t *testing.T) {
	var p SocialPrefs
	if p.Asked() || !p.On() || !p.ShowsCategory("dating") {
		t.Error("the zero value should mean: not asked, on, every category")
	}
	off := false
	p = SocialPrefs{Enabled: &off, Categories: []string{"Social", "gaming"}}
	if !p.Asked() || p.On() {
		t.Error("an explicit false should be asked and off")
	}
	if !p.ShowsCategory("social") || !p.ShowsCategory("GAMING") || p.ShowsCategory("dating") {
		t.Error("categories should match ignoring case and exclude the rest")
	}
}
