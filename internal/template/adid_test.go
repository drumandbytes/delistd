// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package template

import (
	"strings"
	"testing"
	"time"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/config"
)

// An advertising ID must never reach a removal request, whatever the template.
func TestAdvertisingIDNeverRendered(t *testing.T) {
	const id = "6d9f1f2e-7c34-4b4e-9a53-0c1f2d3e4a5b"
	p := config.Profile{FirstName: "Jane", LastName: "Doe", Email: "jane@example.com", Country: "LV",
		AdvertisingIDs: []config.AdvertisingID{{Label: "phone", ID: id}}}
	eng, err := NewEngine()
	if err != nil {
		t.Fatal(err)
	}
	for name := range eng.byName {
		out, err := eng.RenderAt(name, p, broker.Broker{ID: "x", Name: "X", Email: "x@example.com"}, time.Now(), false)
		if err != nil {
			continue
		}
		if strings.Contains(out.Subject+out.Body, id) {
			t.Errorf("template %q renders the advertising ID", name)
		}
	}
}
