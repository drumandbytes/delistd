// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package i18n

import (
	"strings"
	"testing"
)

// A number ahead of a template value must not take the value's slot.
func TestNumberBeforeValueKeepsItsPlace(t *testing.T) {
	doc := []byte("<p>Each letter is a GDPR Article 77 complaint to Some Authority. Without a language chosen below, it is written in lv.</p>")
	got := string(Translate("de", doc))
	if !strings.Contains(got, "77 DSGVO") || !strings.Contains(got, "Some Authority") {
		t.Errorf("slots out of order: %s", got)
	}
}
