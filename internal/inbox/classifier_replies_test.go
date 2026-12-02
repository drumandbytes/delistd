package inbox

import (
	"encoding/json"
	"os"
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
