// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package inbox

import (
	"slices"
	"testing"
)

func TestNormalizeURLRefusesPrivateTargets(t *testing.T) {
	for raw, ok := range map[string]bool{
		"http://169.254.169.254/latest/meta-data/":        false, // cloud metadata
		"http://localhost:8080/opt-out":                   false,
		"http://LOCALHOST/opt-out":                        false,
		"http://127.0.0.1/opt-out":                        false,
		"http://[::1]/opt-out":                            false,
		"http://10.0.0.5/opt-out":                         false,
		"http://192.168.1.1/opt-out":                      false,
		"http://172.16.0.1/opt-out":                       false,
		"http://0.0.0.0/opt-out":                          false,
		"http://169.254.1.1/opt-out":                      false,
		"ftp://example.com/opt-out":                       false,
		"https:///nohost":                                 false,
		"http://example.com/opt-out":                      true,
		"https://www.somebroker.com/privacy-request?id=1": true,
		"http://8.8.8.8/opt-out":                          true,
		"https://example.com/opt-out).":                   true, // trailing punctuation is trimmed
	} {
		if got := normalizeURL(raw) != ""; got != ok {
			t.Errorf("normalizeURL(%q) kept = %v, want %v", raw, got, ok)
		}
	}
}

func TestPrivateHost(t *testing.T) {
	for host, want := range map[string]bool{
		"localhost": true, "127.0.0.2": true, "0.0.0.0": true, "::1": true, "10.1.2.3": true,
		"172.16.5.5": true, "172.31.255.255": true, "192.168.0.1": true, "169.254.169.254": true,
		"224.0.0.1":   true,
		"example.com": false, "8.8.8.8": false, "172.32.0.1": false,
		"internal.corp": false, // a name, and names are not resolved
	} {
		if got := privateHost(host); got != want {
			t.Errorf("privateHost(%q) = %v, want %v", host, got, want)
		}
	}
}

func TestLinksInHTML(t *testing.T) {
	doc := `<p>Confirm <a class="btn" href="https://acme.example/confirm?t=1&amp;u=2">here</a>
	or visit https://acme.example/portal.</p><a name="x">no href</a><img src="https://img.example/x.png">`
	want := []string{"https://acme.example/confirm?t=1&u=2", "https://acme.example/portal."}
	if got := linksInHTML(doc); !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestIsTracker(t *testing.T) {
	for url, want := range map[string]bool{
		"https://broker.example/open.gif":        true,
		"https://broker.example/pixel/a.png":     true,
		"https://broker.example/logo.png":        false,
		"https://broker.example/privacy/opt-out": false,
	} {
		if got := isTracker(url); got != want {
			t.Errorf("isTracker(%q) = %v", url, got)
		}
	}
}

func TestPrimaryURLsCompareTheHostNotTheWholeURL(t *testing.T) {
	evil := "https://evil.example/optout?ref=spokeo.com"
	real := "https://www.spokeo.com/optout"
	urls := ExtractedURLs{FormURLs: []string{evil, real}, ConfirmationURLs: []string{evil, "https://WWW.Spokeo.com/confirm?t=1"}}
	if got := GetPrimaryFormURL(urls, "spokeo.com"); got != real {
		t.Errorf("form: %q", got)
	}
	if got := GetPrimaryConfirmationURL(urls, "spokeo.com"); got != "https://WWW.Spokeo.com/confirm?t=1" {
		t.Errorf("confirm: %q", got)
	}
	if got := GetPrimaryConfirmationURL(urls, ""); got != evil {
		t.Errorf("empty domain must match nothing and fall back to the first: %q", got)
	}
	if onDomain("https://notspokeo.com/x", "spokeo.com") || onDomain(real, "") {
		t.Error("suffix without a dot, or empty domain, matched")
	}
}

// A link that finishes a request must not be offered as the form to fill in.
func TestOneTimeConfirmLinkIsNotAForm(t *testing.T) {
	for link, form := range map[string]bool{
		"https://nyne.ai/privacy-request-form/verify?t=abc": false,
		"https://x.example/opt-out/confirm/abc123":          false,
		"https://nyne.ai/privacy-request-form/":             true,
		"https://x.example/opt-out/verify":                  true, // no token: a step of the form
		"https://x.example/opt-out?step=verify":             true,
	} {
		u := ParseEmailURLs(&Email{Body: "Go to " + link})
		if (len(u.FormURLs) == 1) != form {
			t.Errorf("%s: form links %q, want a form: %v", link, u.FormURLs, form)
		}
		if !form && GetPrimaryConfirmationURL(u, "") != link {
			t.Errorf("%s is not the confirmation link", link)
		}
	}
}
