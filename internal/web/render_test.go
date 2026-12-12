// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"bytes"
	"fmt"
	"html/template"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"golang.org/x/net/html"
)

func TestPagesAreServedAsHTML(t *testing.T) {
	s := smokeServer(t)
	rec := httptest.NewRecorder()
	s.setupRouter().ServeHTTP(rec, loopbackRequest(http.MethodGet, "/", nil))
	if got := rec.Header().Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Errorf("Content-Type = %q", got)
	}
}

// A template that fails halfway must not leave half a page in front of the
// error: nothing is sent until the whole page has rendered.
func TestFailedRenderSendsOnlyTheError(t *testing.T) {
	tmpl := template.Must(template.New("x").Parse(`<p>before</p>{{index .Missing 3}}<p>after</p>`))
	rec := httptest.NewRecorder()
	writeHTML(rec, tmpl, "", map[string]any{"Missing": []int{}})
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "before") {
		t.Errorf("partial output leaked: %q", rec.Body.String())
	}
}

func TestEveryTemplateParses(t *testing.T) {
	set, err := loadTemplates()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"dashboard.html", "brokers.html", "partials/broker-list.html", "setup/welcome.html"} {
		if set[name] == nil {
			t.Errorf("template %s missing", name)
		}
	}
}

func TestRateLimiterWindow(t *testing.T) {
	rl := NewRateLimiter(2, 50*time.Millisecond)
	for i := 0; i < 2; i++ {
		if !rl.Allow("a") {
			t.Fatalf("hit %d is within the limit", i+1)
		}
	}
	if rl.Allow("a") {
		t.Error("a third hit inside the window must be refused")
	}
	if !rl.Allow("b") {
		t.Error("keys are limited separately")
	}
	time.Sleep(60 * time.Millisecond)
	if !rl.Allow("a") {
		t.Error("the window slides: a hit is allowed once the old ones have left it")
	}
}

// One client exhausting an endpoint's limit leaves another client's alone,
// and idle per-client keys don't pile up.
func TestRateLimiterIsPerClient(t *testing.T) {
	rl := NewRateLimiter(1, 50*time.Millisecond)
	req := func(addr string) *http.Request {
		r := httptest.NewRequest(http.MethodPost, "/unlock", nil)
		r.RemoteAddr = addr
		return r
	}
	if !rl.Allow(rateKey(req("10.0.0.5:4000"), "unlock")) || rl.Allow(rateKey(req("10.0.0.5:4001"), "unlock")) {
		t.Fatal("the same client on another port must share its limit")
	}
	if !rl.Allow(rateKey(req("127.0.0.1:5000"), "unlock")) {
		t.Error("another client was locked out")
	}
	for i := range maxRateKeys {
		rl.Allow(fmt.Sprint("client-", i))
	}
	time.Sleep(60 * time.Millisecond)
	rl.Allow("latest")
	if n := len(rl.hits); n != 1 {
		t.Errorf("%d keys kept, idle ones were not pruned", n)
	}
}

func TestCurrentPathKeepsQueryOnGetAndFallsHomeOnPost(t *testing.T) {
	s := smokeServer(t)
	rec := httptest.NewRecorder()
	s.setupRouter().ServeHTTP(rec, loopbackRequest(http.MethodGet, "/pipeline?view=x", nil))
	if !strings.Contains(rec.Body.String(), `name="redirect" value="/pipeline?view=x"`) {
		t.Error("GET page should carry its query string in the redirect field")
	}
	rec = httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	s.renderWithCSRF(rec, req, "settings.html", map[string]interface{}{"Title": "Settings"})
	if strings.Contains(rec.Body.String(), `value="/x"`) {
		t.Error("a POST re-render must not redirect back to its POST-only path")
	}
}

func TestBrokerShowMoreIsNotInsideMobileOnlyContainer(t *testing.T) {
	s := smokeServer(t)
	var buf bytes.Buffer
	data := map[string]any{"Brokers": []BrokerWithStatus{{}}, "Filtered": 5, "Total": 5, "Limit": 1}
	if err := s.templates["partials/broker-list.html"].Execute(&buf, data); err != nil {
		t.Fatal(err)
	}
	doc, err := html.Parse(&buf)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	var walk func(n *html.Node, hidden bool)
	walk = func(n *html.Node, hidden bool) {
		if n.Type == html.ElementNode {
			for _, a := range n.Attr {
				if a.Key == "class" && slices.Contains(strings.Fields(a.Val), "md:hidden") {
					hidden = true
				}
			}
			if n.Data == "button" && strings.Contains(renderText(n), "more") {
				found = true
				if hidden {
					t.Error("Show more is inside an md:hidden ancestor: desktop can't load more")
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c, hidden)
		}
	}
	walk(doc, false)
	if !found {
		t.Fatal("no Show more button rendered")
	}
}

func renderText(n *html.Node) string {
	if n.Type == html.TextNode {
		return n.Data
	}
	var b strings.Builder
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		b.WriteString(renderText(c))
	}
	return b.String()
}
