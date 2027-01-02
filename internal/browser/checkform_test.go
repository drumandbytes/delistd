// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package browser

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

const plainFormHTML = `<!doctype html><html><body>
<h1>Opt out</h1>
<form action="/submit" method="post">
  <label for="fn">Full name</label>
  <input type="text" id="fn" name="full_name" required>
  <label for="em">Email address</label>
  <input type="email" id="em" name="email" required>
  <input type="tel" name="phone" placeholder="Phone">
  <label for="idfile">Upload your ID</label>
  <input type="file" id="idfile" name="id_document">
  <input type="hidden" name="csrf" value="x">
  <button type="submit">Send</button>
</form>
<p>We will send you a confirmation email to verify your request.</p>
</body></html>`

func TestParseFormHTML_PlainForm(t *testing.T) {
	var res FormInspection
	parseFormHTML(plainFormHTML, &res)

	if res.Builder != "HTML form" {
		t.Errorf("builder = %q, want HTML form", res.Builder)
	}
	if !res.HasForm {
		t.Error("HasForm = false, want true")
	}
	if !res.NeedsID {
		t.Error("NeedsID = false, want true (file input)")
	}
	if !res.NeedsEmailConfirmation {
		t.Error("NeedsEmailConfirmation = false, want true")
	}
	// hidden and submit must be dropped; the four real fields kept
	if got := len(res.Fields); got != 4 {
		t.Fatalf("fields = %d, want 4: %+v", got, res.Fields)
	}
	byName := map[string]FormField{}
	for _, f := range res.Fields {
		byName[f.Name] = f
	}
	if f := byName["full_name"]; f.Type != "text" || !f.Required || f.Label != "Full name" {
		t.Errorf("full_name = %+v", f)
	}
	if f := byName["email"]; f.Type != "email" || !f.Required {
		t.Errorf("email = %+v", f)
	}
	if f := byName["phone"]; f.Required {
		t.Errorf("phone should not be required: %+v", f)
	}
	if f := byName["id_document"]; f.Type != "file" {
		t.Errorf("id_document type = %q, want file", f.Type)
	}
}

func TestParseFormHTML_IDWordingWithoutFile(t *testing.T) {
	var res FormInspection
	parseFormHTML(`<form><input name="x"></form><p>Please attach a government-issued photo ID.</p>`, &res)
	if !res.NeedsID {
		t.Error("NeedsID = false, want true from wording")
	}
}

func TestParseFormHTML_Builders(t *testing.T) {
	cases := map[string]string{
		"OneTrust":     `<html><head><script src="https://cdn.onetrust.com/otSDKStub.js"></script></head><body><form><input name="a"></form></body></html>`,
		"Google Forms": `<html><body>var FB_PUBLIC_LOAD_DATA_ = [[...]];</body></html>`,
		"HTML form":    `<html><body><form><input name="a"></form></body></html>`,
		"unknown":      `<html><body><p>nothing here</p></body></html>`,
	}
	for want, htmlStr := range cases {
		var res FormInspection
		parseFormHTML(htmlStr, &res)
		if res.Builder != want {
			t.Errorf("builder = %q, want %q", res.Builder, want)
		}
	}
}

func TestParseFormHTML_NoForm(t *testing.T) {
	var res FormInspection
	parseFormHTML(`<html><body><p>Email privacy@example.com to opt out.</p></body></html>`, &res)
	if res.HasForm {
		t.Error("HasForm = true, want false")
	}
	if res.Note == "" {
		t.Error("expected a note when no form is found")
	}
}

func TestInspect_FetchesAndParses(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(plainFormHTML))
	}))
	defer srv.Close()

	host := hostOnly(t, srv.URL)
	fi := NewFormInspector([]string{host})
	fi.client = &http.Client{Transport: srv.Client().Transport}

	ins, err := fi.Inspect(srv.URL + "/optout")
	if err != nil {
		t.Fatalf("Inspect: %v", err)
	}
	if !ins.HasForm || !ins.NeedsID || len(ins.Fields) != 4 {
		t.Errorf("unexpected inspection: %+v", ins)
	}
}

func TestInspect_RejectsOffDomainURL(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(plainFormHTML))
	}))
	defer srv.Close()

	fi := NewFormInspector([]string{"some-other-broker.example"})
	fi.client = &http.Client{Transport: srv.Client().Transport}

	if _, err := fi.Inspect(srv.URL + "/optout"); err == nil {
		t.Error("expected an error for a URL off the broker's domains")
	}
}

func TestInspect_RejectsPlainHTTP(t *testing.T) {
	fi := NewFormInspector(nil)
	if _, err := fi.Inspect("http://example.com/optout"); err == nil {
		t.Error("expected an error for a plain-http URL")
	}
}
