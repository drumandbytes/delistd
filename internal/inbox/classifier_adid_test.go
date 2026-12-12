// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package inbox

import "testing"

func TestAsksForAdID(t *testing.T) {
	cases := []struct {
		name, subject, body string
		want                bool
	}{
		{"maid", "Re: Erasure request", "We hold no names or emails, only MAIDs. Please send your MAID.", true},
		{"idfa", "", "Please provide your IDFA or AAID so we can act.", true},
		{"spelled out", "", "We need your mobile advertising identifier.", true},
		{"german", "", "Bitte senden Sie uns Ihre Werbe-ID.", true},
		{"french", "", "Merci de nous communiquer votre identifiant publicitaire.", true},
		{"swedish", "", "Vi behöver ditt reklam-ID.", true},
		{"subject only", "Need your advertising ID", "Thanks.", true},
		{"the word maid", "", "The maid service is not part of our business.", false},
		{"upload id", "", "Please upload ID so we can verify you. We had ID problems before.", false},
		{"mobile identifier", "", "Your mobile identifier of the phone number is not enough.", false},
		{"unrelated", "", "Your data has been deleted.", false},
		{"quoted request", "", "We have deleted it.\n\nOn Mon, 1 Dec 2026, Someone wrote:\n> please erase my data, I have no advertising ID to give", false},
		{"quoted with >", "", "Done.\n> your MAID is not needed", false},
	}
	for _, c := range cases {
		if got := AsksForAdID(&Email{Subject: c.subject, Body: c.body}); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
	if !ClassifyResponse(&Email{Subject: "Re: request", Body: "We only hold MAIDs. Send your MAID."}).AsksForAdID {
		t.Error("ClassifyResponse did not set AsksForAdID")
	}
}
