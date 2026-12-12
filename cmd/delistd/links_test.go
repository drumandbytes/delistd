// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/drumandbytes/delistd/internal/history"
)

func TestStoredLinksForSkipsDoneBrokersAndDedupes(t *testing.T) {
	store, err := history.NewStore(filepath.Join(t.TempDir(), "h.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = store.Close() }()
	for _, b := range []string{"fresh", "filled", "done"} {
		if err := store.Add(&history.Record{ProfileID: "p", BrokerID: b, Status: history.StatusSent, SentAt: time.Now()}); err != nil {
			t.Fatal(err)
		}
		// the same form URL arrives in three replies
		for range 3 {
			_ = store.AddBrokerResponse(&history.BrokerResponse{ProfileID: "p", BrokerID: b, ResponseType: "form_required", FormURL: "https://" + b + ".example/f", ConfirmURL: "https://" + b + ".example/c"})
		}
	}
	_ = store.UpdatePipelineStatus("p", "filled", history.PipelineFormFilled)
	_ = store.UpdatePipelineStatus("p", "done", history.PipelineConfirmed)

	form := func(r history.BrokerResponse) string { return r.FormURL }
	got, err := storedLinksFor(store, "p", "form_required", "", "", true, history.PipelineFormFilled, form, "none")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].BrokerID != "fresh" {
		t.Errorf("fill --pending = %+v, want one link for the broker still at the start", got)
	}
}
