package main

import (
	"slices"
	"testing"

	"github.com/drumandbytes/delistd/internal/broker"
)

func TestGuideLangs(t *testing.T) {
	tests := []struct {
		name string
		b    broker.Broker
		want []string
	}{
		{"us-only broker", broker.Broker{Region: "us"}, nil},
		{"us region with a US country list", broker.Broker{Region: "us", Countries: []string{"US"}}, nil},
		{"german bureau", broker.Broker{Region: "eu", Countries: []string{"DE", "AT"}}, []string{"de"}},
		{"belgium has two", broker.Broker{Region: "eu", Countries: []string{"BE"}}, []string{"fr", "nl"}},
		{"swiss only is not EU/EEA", broker.Broker{Region: "eu", Countries: []string{"CH"}}, nil},
		{"uk and ireland read English", broker.Broker{Region: "eu", Countries: []string{"GB", "IE"}}, nil},
		{"mixed EU and non-EU keeps the EU language", broker.Broker{Region: "eu", Countries: []string{"DE", "CH"}}, []string{"de"}},
	}
	for _, tt := range tests {
		if got := guideLangs(tt.b); !slices.Equal(got, tt.want) {
			t.Errorf("%s: got %v, want %v", tt.name, got, tt.want)
		}
	}

	for _, r := range []string{"eu", "global"} {
		got := guideLangs(broker.Broker{Region: r})
		if len(got) != 23 || slices.Contains(got, "en") {
			t.Errorf("region %s with no countries: got %d languages (%v), want the 23 EU/EEA ones", r, len(got), got)
		}
	}
}

func TestCountryNamesIn(t *testing.T) {
	b := broker.Broker{Countries: []string{"DE", "AT"}}
	if got := countryNamesIn(b, "de"); got != "Deutschland / Österreich" {
		t.Errorf("de: %q", got)
	}
	if got := countryNamesIn(b, "fr"); got != "Allemagne / Autriche" {
		t.Errorf("fr: %q", got)
	}
}
