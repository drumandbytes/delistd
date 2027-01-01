// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package inbox

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// testdata/broker_replies.json: wording lifted from real broker replies, with
// the verdict each one has to get.
func TestBrokerReplies(t *testing.T) {
	raw, err := os.ReadFile("testdata/broker_replies.json")
	if err != nil {
		t.Fatal(err)
	}
	var replies []struct {
		Name, Subject, Body string
		Want                ResponseType
	}
	if err := json.Unmarshal(raw, &replies); err != nil {
		t.Fatal(err)
	}
	for _, r := range replies {
		t.Run(r.Name, func(t *testing.T) {
			got := ClassifyResponse(&Email{Subject: r.Subject, Body: r.Body})
			if got.Type != r.Want {
				t.Errorf("got %s (confidence %.2f), want %s", got.Type, got.Confidence, r.Want)
			}
			if got.Confidence == 1 && got.NeedsReview {
				t.Error("a test email should not need review")
			}
		})
	}
}

// Negated or future wording must not close a request as removed.
func TestNegatedSuccessIsNotSuccess(t *testing.T) {
	for _, e := range []Email{
		{Subject: "Re: your request", Body: "We are unable to confirm that your data has been deleted at this time."},
		{Subject: "Your data was not deleted"},
		{Subject: "Account could not be deleted"},
		{Subject: "Re: your request", Body: "Your data will be deleted once you verify your identity. Your request has been processed pending verification."},
		// verb-object completion wordings must still be dropped when a future
		// or conditional word precedes them, so the added success phrases can
		// not close a request a broker has only promised to action.
		{Subject: "Re: your request", Body: "Once you verify your identity, we will delete the data we hold and remove you from our database."},
		{Subject: "Re: your request", Body: "We will complete our deletion of your records within 30 days and no further action is needed now."},
		{Subject: "Re: your request", Body: "To have us delete the data we hold, please complete the form on our privacy portal."},
	} {
		got := ClassifyResponse(&e)
		if got.Type == ResponseSuccess && !got.NeedsReview {
			t.Errorf("%q / %q: success at %.2f without review", e.Subject, e.Body, got.Confidence)
		}
	}
	// done-tense wording is still a success
	if got := ClassifyResponse(&Email{Subject: "Your data has been deleted"}); got.Type != ResponseSuccess {
		t.Errorf("done-tense subject: got %s", got.Type)
	}
	// a success that also asks for a form goes to review
	if got := ClassifyResponse(&Email{Body: "We have removed your profile. Please complete the form to finish."}); got.Type == ResponseSuccess && !got.NeedsReview {
		t.Error("success with a form request not sent to review")
	}
}

// An acknowledgment that quotes our own letter ("Confirm the deletion to me in
// writing", "tell the recipients to do the same") must stay pending: the
// quoted request is not the broker's answer.
func TestAcknowledgmentQuotingOurLetterStaysPending(t *testing.T) {
	letter := "Under Article 17 of the GDPR I ask you to delete all personal data you hold about me.\n" +
		"1. Delete all personal data about me from your databases.\n" +
		"2. Remove it from any data broker networks and partner sharing arrangements, and tell the recipients to do the same.\n" +
		"3. Confirm the deletion to me in writing.\n" +
		"If you need anything more to verify my identity or find my records, reply to m@x.com."
	quoted := "> " + strings.ReplaceAll(letter, "\n", "\n> ")
	for name, body := range map[string]string{
		"on-wrote":  "We received your request and will respond within 30 days.\n\nOn Mon, 7 Dec 2026, M <m@x.com> wrote:\n" + quoted,
		"original":  "We received your request.\n\n-----Original Message-----\nFrom: m@x.com\n" + letter,
		"no-header": "We received your request and will respond within 30 days.\n\n" + quoted,
	} {
		got := ClassifyResponse(&Email{Subject: "Re: Erasure request", Body: body})
		if got.Type != ResponsePending {
			t.Errorf("%s: got %s (review=%v), want pending", name, got.Type, got.NeedsReview)
		}
	}
}
