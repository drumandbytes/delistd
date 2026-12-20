// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package broker

import (
	"slices"
	"testing"
)

func ids(bs []Broker) []string {
	out := make([]string, 0, len(bs))
	for _, b := range bs {
		out = append(out, b.ID)
	}
	return out
}

func TestSelectFiltersAreIndependent(t *testing.T) {
	db := &BrokerDatabase{Brokers: []Broker{
		{ID: "a", Name: "Alpha", Region: "us", Category: "people-search"},
		{ID: "b", Name: "Beta", Region: "EU", Category: "marketing"},
		{ID: "c", Name: "Gamma", Region: "global", Category: "marketing"},
	}}
	for _, tc := range []struct {
		name                          string
		ids, regions, cats, ex, exCat []string
		want                          []string
	}{
		{"no filter", nil, nil, nil, nil, nil, []string{"a", "b", "c"}},
		{"category only", nil, nil, []string{"Marketing"}, nil, nil, []string{"b", "c"}},
		{"region only, case-insensitive", nil, []string{"eu"}, nil, nil, nil, []string{"b"}},
		{"region and category intersect", nil, []string{"eu", "us"}, []string{"marketing"}, nil, nil, []string{"b"}},
		{"excluded by name", nil, nil, nil, []string{"alpha"}, nil, []string{"b", "c"}},
		{"excluded category wins over wanted id", []string{"b"}, nil, nil, nil, []string{"marketing"}, nil},
		{"id with no match", []string{"zzz"}, nil, nil, nil, nil, nil},
	} {
		got := ids(db.Select(tc.ids, tc.regions, tc.cats, tc.ex, tc.exCat))
		if !slices.Equal(got, tc.want) && !(len(got) == 0 && len(tc.want) == 0) {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}
}
