// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package evidence

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/drumandbytes/delistd/internal/config"
)

// The evidence report is what a person hands to a regulator or a broker; a
// device ID in it would link them to the device.
func TestReportNeverHoldsAdvertisingID(t *testing.T) {
	const id = "6d9f1f2e-7c34-4b4e-9a53-0c1f2d3e4a5b"
	p := config.Profile{FirstName: "Jane", LastName: "Doe", Email: "jane@example.com", Country: "LV",
		AdvertisingIDs: []config.AdvertisingID{{Label: "phone", ID: id}}}
	rep := Build(p, nil, nil, testBrokerDB(), testEngine(t), time.Time{}, time.Now())
	js, _ := json.Marshal(rep)
	if strings.Contains(string(js), id) || strings.Contains(html(t, rep), id) {
		t.Error("the advertising ID reached the evidence report")
	}
}
