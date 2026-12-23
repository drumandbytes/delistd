// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package email

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/drumandbytes/delistd/internal/history"
	"github.com/drumandbytes/delistd/internal/smtptest"
)

// A lost answer to the end of DATA must not be retried; a 4xx or 5xx must be.
func TestLostFinalReplyIsUnconfirmed(t *testing.T) {
	for _, tc := range []struct {
		reply string
		want  history.Status
	}{
		{"", history.StatusUnconfirmed},
		{"451 try later", history.StatusFailed},
		{"554 refused", history.StatusFailed},
	} {
		relay := smtptest.Start(t)
		relay.AfterData(tc.reply)
		ec := relay.Email("me@example.org")
		store, err := history.NewStore(filepath.Join(t.TempDir(), "history.db"))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = store.Close() })
		res := NewSMTPSender(ec.SMTP, ec.From).Send(context.Background(), Message{From: ec.From, To: "dpo@x.example", Subject: "s", Body: "b"})
		if res.Success || res.Uncertain != (tc.want == history.StatusUnconfirmed) {
			t.Fatalf("%q: result = %+v", tc.reply, res)
		}
		if err := store.Add(&history.Record{BrokerID: "a", Status: tc.want, SentAt: time.Now()}); err != nil {
			t.Fatal(err)
		}
		st, err := store.GetBrokerStatus("", "a")
		if err != nil {
			t.Fatal(err)
		}
		held := !history.MatchesFilter("eligible", &st, time.Now(), 0)
		if held != res.Uncertain {
			t.Errorf("%q: held back = %v", tc.reply, held)
		}
		if n, _ := store.CountSentSince("", time.Now().Add(-time.Hour)); (n == 1) != res.Uncertain {
			t.Errorf("%q: counted %d toward the daily cap", tc.reply, n)
		}
		if n, _ := store.MarkFailed("", "a", "not in Sent"); (n == 1) != res.Uncertain {
			t.Errorf("%q: mark-bounced changed %d rows", tc.reply, n)
		}
	}
}
