// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package inbox

import "testing"

// FuzzClassifyResponse feeds the reply classifier arbitrary mail: a broker reply is
// untrusted text, so it must never panic and must stay inside its documented range.
func FuzzClassifyResponse(f *testing.F) {
	f.Add("Your request has been processed", "We have deleted your data.", "", "privacy@broker.example")
	f.Add("Please confirm", "Click https://broker.example/confirm?t=1 to confirm", "<a href=\"https://broker.example/c\">confirm</a>", "no-reply@broker.example")
	f.Add("", "", "<a href=\"http://127.0.0.1/x\">x</a>", "")
	f.Add("Re: Delistd test", "http://[::1]/admin https://169.254.169.254/latest", "<img src=//evil.example/p.gif>", "a@b")
	f.Fuzz(func(t *testing.T, subject, body, html, from string) {
		res := ClassifyResponse(&Email{Subject: subject, Body: body, HTMLBody: html, From: from})
		if res.Confidence < 0 || res.Confidence > 1 {
			t.Fatalf("confidence %v outside [0,1]", res.Confidence)
		}
	})
}
