// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package email

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/history"
)

func brokersN(n int) []broker.Broker {
	var out []broker.Broker
	for i := 0; i < n; i++ {
		out = append(out, broker.Broker{ID: string(rune('a' + i)), Name: string(rune('A' + i)), Email: string(rune('a'+i)) + "@x.example"})
	}
	return out
}

func recFor(b broker.Broker, status history.Status, errText string) *history.Record {
	return &history.Record{BrokerID: b.ID, Status: status, Error: errText}
}

func TestBatchCountsRecordsAndSkips(t *testing.T) {
	list := brokersN(4)
	list[1].Email = " " // nothing to send to
	var recorded, skipped []string
	b := &Batch{
		Budget: -1,
		Attempt: func(_ context.Context, br broker.Broker) (*history.Record, error) {
			switch br.ID {
			case "c":
				return nil, errors.New("render failed")
			case "d":
				return recFor(br, history.StatusFailed, "connection refused"), nil
			}
			return recFor(br, history.StatusSent, ""), nil
		},
		Record:  func(r *history.Record) error { recorded = append(recorded, r.BrokerID); return nil },
		Skipped: func(_ int, br broker.Broker) { skipped = append(skipped, br.ID) },
	}
	res := b.Run(context.Background(), list)
	if res.Sent != 1 || res.Failed != 2 || res.Skipped != 1 || res.Stop != StopNone {
		t.Errorf("result = %+v", res)
	}
	if len(recorded) != 2 || recorded[0] != "a" || recorded[1] != "d" {
		t.Errorf("recorded %v; a render failure has no record to store", recorded)
	}
	if len(skipped) != 1 || skipped[0] != "b" {
		t.Errorf("skipped %v", skipped)
	}
}

func TestBatchStopsAfterThreeAuthFailuresInARow(t *testing.T) {
	var after []Attempt
	b := &Batch{
		Budget: -1,
		Attempt: func(_ context.Context, br broker.Broker) (*history.Record, error) {
			return recFor(br, history.StatusFailed, authFailedText), nil
		},
		After: func(a Attempt) { after = append(after, a) },
	}
	res := b.Run(context.Background(), brokersN(6))
	if res.Stop != StopAuth || res.Failed != 3 || res.Left != 3 || len(after) != 3 {
		t.Errorf("result = %+v after=%d", res, len(after))
	}
}

func TestBatchAuthCounterResetsOnASuccess(t *testing.T) {
	n := 0
	b := &Batch{
		Budget: -1,
		Attempt: func(_ context.Context, br broker.Broker) (*history.Record, error) {
			n++
			if n%3 == 0 {
				return recFor(br, history.StatusSent, ""), nil
			}
			return recFor(br, history.StatusFailed, authFailedText), nil
		},
	}
	if res := b.Run(context.Background(), brokersN(9)); res.Stop != StopNone || res.Sent != 3 || res.Failed != 6 {
		t.Errorf("result = %+v", res)
	}
}

func TestBatchBudgetAndCancel(t *testing.T) {
	ok := func(_ context.Context, br broker.Broker) (*history.Record, error) {
		return recFor(br, history.StatusSent, ""), nil
	}
	res := (&Batch{Budget: 2, Attempt: ok}).Run(context.Background(), brokersN(5))
	if res.Stop != StopDailyLimit || res.Sent != 2 || res.Left != 3 {
		t.Errorf("budget: %+v", res)
	}
	if res := (&Batch{Budget: 0, Attempt: ok}).Run(context.Background(), brokersN(2)); res.Stop != StopDailyLimit || res.Left != 2 {
		t.Errorf("empty budget: %+v", res)
	}

	ctx, cancel := context.WithCancel(context.Background())
	b := &Batch{Budget: -1, Attempt: ok, After: func(a Attempt) {
		if a.Index == 1 {
			cancel()
		}
	}}
	if res := b.Run(ctx, brokersN(5)); res.Stop != StopCancelled || res.Sent != 2 || res.Left != 3 {
		t.Errorf("cancel: %+v", res)
	}
}

func TestBatchPacingAndTimeout(t *testing.T) {
	var gaps []time.Time
	b := &Batch{
		Budget: -1, RateLimit: 30 * time.Millisecond, SendTimeout: time.Second,
		Attempt: func(ctx context.Context, br broker.Broker) (*history.Record, error) {
			if _, ok := ctx.Deadline(); !ok {
				t.Error("no per-send deadline")
			}
			gaps = append(gaps, time.Now())
			return recFor(br, history.StatusSent, ""), nil
		},
	}
	b.Run(context.Background(), brokersN(3))
	if len(gaps) != 3 || gaps[2].Sub(gaps[0]) < 55*time.Millisecond {
		t.Errorf("attempts not paced: %v", gaps)
	}

	// a cancelled context cuts the pause short
	ctx, cancel := context.WithCancel(context.Background())
	slow := &Batch{Budget: -1, RateLimit: time.Hour, Attempt: func(_ context.Context, br broker.Broker) (*history.Record, error) {
		cancel()
		return recFor(br, history.StatusSent, ""), nil
	}}
	done := make(chan BatchResult)
	go func() { done <- slow.Run(ctx, brokersN(2)) }()
	select {
	case res := <-done:
		if res.Stop != StopCancelled {
			t.Errorf("result = %+v", res)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("the rate-limit pause ignored cancellation")
	}
}

// A broker's "not authorized to relay" is not a login problem and must not
// stop the batch; the stored text of a real login failure does.
func TestBatchOnlyStopsOnRealAuthFailures(t *testing.T) {
	b := &Batch{Budget: -1, Attempt: func(_ context.Context, br broker.Broker) (*history.Record, error) {
		return recFor(br, history.StatusFailed, "recipient rejected by server (550) not authorized to relay"), nil
	}}
	if res := b.Run(context.Background(), brokersN(6)); res.Stop != StopNone || res.Failed != 6 {
		t.Errorf("result = %+v", res)
	}
}

func TestBatchRetriesRecordAndRemembersUnrecordedSend(t *testing.T) {
	old := recordRetryDelay
	recordRetryDelay = time.Millisecond
	defer func() { recordRetryDelay = old }()

	calls := 0
	b := &Batch{Budget: -1, Profile: config.NamedProfile{ID: "p-retry"},
		Attempt: func(_ context.Context, br broker.Broker) (*history.Record, error) {
			return recFor(br, history.StatusSent, ""), nil
		},
		Record: func(*history.Record) error {
			if calls++; calls < 3 {
				return errors.New("database is locked")
			}
			return nil
		}}
	var got []Attempt
	b.After = func(a Attempt) { got = append(got, a) }
	if res := b.Run(context.Background(), brokersN(1)); res.Sent != 1 || calls != 3 || got[0].RecordErr != nil {
		t.Fatalf("a transient write failure should be retried: calls=%d res=%+v err=%v", calls, res, got[0].RecordErr)
	}

	// permanent failure: reported as sent-but-not-recorded, and not sent again
	sends := 0
	b = &Batch{Budget: -1, Profile: config.NamedProfile{ID: "p-lost"},
		Attempt: func(_ context.Context, br broker.Broker) (*history.Record, error) {
			sends++
			return recFor(br, history.StatusSent, ""), nil
		},
		Record: func(*history.Record) error { return errors.New("disk full") },
		After:  func(a Attempt) { got = append(got[:0], a) }}
	res := b.Run(context.Background(), brokersN(1))
	if res.Sent != 1 || !errors.Is(got[0].RecordErr, ErrSentNotRecorded) || !SentButUnrecorded("p-lost", "a") {
		t.Fatalf("res=%+v err=%v", res, got[0].RecordErr)
	}
	if res := b.Run(context.Background(), brokersN(1)); sends != 1 || res.Sent != 0 || res.Skipped != 1 {
		t.Errorf("second run mailed again: sends=%d res=%+v", sends, res)
	}
}

// The journal in the store, not just process memory, stops a resend.
func TestJournaledSendIsSkippedAfterARestart(t *testing.T) {
	store, err := history.NewStore(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	_ = store.Close() // writes fail, the journal file still works
	old := recordRetryDelay
	recordRetryDelay = time.Millisecond
	defer func() { recordRetryDelay = old }()

	sends := 0
	mk := func() *Batch {
		return &Batch{Budget: -1, Profile: config.NamedProfile{ID: "p-journal"}, Store: store,
			Attempt: func(_ context.Context, br broker.Broker) (*history.Record, error) {
				sends++
				return recFor(br, history.StatusSent, ""), nil
			},
			Record: func(*history.Record) error { return errors.New("disk full") }}
	}
	if res := mk().Run(context.Background(), brokersN(1)); res.Sent != 1 {
		t.Fatalf("res=%+v", res)
	}
	unrecordedMu.Lock() // the "restart": process memory is gone
	clear(unrecordedSent)
	unrecordedMu.Unlock()
	if res := mk().Run(context.Background(), brokersN(1)); sends != 1 || res.Skipped != 1 {
		t.Errorf("mailed again after a restart: sends=%d res=%+v", sends, res)
	}
}
