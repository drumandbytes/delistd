// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package history

import (
	"path/filepath"
	"testing"
	"time"
)

func TestHasMessageID(t *testing.T) {
	store, err := NewStore(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = store.Close() }()
	if err := store.Add(&Record{ProfileID: "jane", BrokerID: "acme", BrokerName: "Acme", Email: "p@acme.example", Template: "gdpr",
		Status: StatusSent, SentAt: time.Now(), MessageID: "<Ours-1@delistd.example>"}); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		profile, broker string
		ids             []string
		want            bool
	}{
		{"jane", "acme", []string{"<ours-1@delistd.example>"}, true},
		{"jane", "acme", []string{"", "x@y", " OURS-1@delistd.example "}, true},
		{"jane", "acme", []string{"other@x"}, false},
		{"jane", "other", []string{"ours-1@delistd.example"}, false},
		{"john", "acme", []string{"ours-1@delistd.example"}, false},
		{"jane", "acme", nil, false},
		{"jane", "acme", []string{"", "<>"}, false},
	} {
		if got := store.HasMessageID(tc.profile, tc.broker, tc.ids); got != tc.want {
			t.Errorf("%+v: got %v", tc, got)
		}
	}
}

func TestUnrecordedSendsSinceMatchesSingleLookup(t *testing.T) {
	store, err := NewStore(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = store.Close() }()
	for _, id := range []string{"a", "b"} {
		if err := store.JournalUnrecordedSend(&Record{ProfileID: "jane", BrokerID: id, SentAt: time.Now()}); err != nil {
			t.Fatal(err)
		}
	}
	if err := store.JournalUnrecordedSend(&Record{ProfileID: "john", BrokerID: "c", SentAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	got := store.UnrecordedSendsSince("broker", "jane")
	if len(got) != 2 || got["a"].IsZero() || got["b"].IsZero() || !got["c"].IsZero() {
		t.Errorf("got %v", got)
	}
	if _, ok := store.UnrecordedSendSince("broker", "jane", "a"); !ok {
		t.Error("single lookup disagrees")
	}
}
