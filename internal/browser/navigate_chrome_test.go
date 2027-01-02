// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package browser

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/drumandbytes/delistd/internal/config"
)

// optOutSite serves one opt-out page and records the submitted form.
type optOutSite struct {
	*httptest.Server
	mu          sync.Mutex
	submitted   map[string]string
	answerAfter time.Duration // how long the POST takes
}

func newOptOutSite(t *testing.T, page string) *optOutSite {
	t.Helper()
	s := &optOutSite{}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			_ = r.ParseForm()
			s.mu.Lock()
			s.submitted = map[string]string{}
			for k := range r.PostForm {
				s.submitted[k] = r.PostForm.Get(k)
			}
			s.mu.Unlock()
			time.Sleep(s.answerAfter)
			_, _ = w.Write([]byte("<html><body>Request received</body></html>"))
			return
		}
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(page))
	}))
	t.Cleanup(s.Close)
	return s
}

func (s *optOutSite) form() map[string]string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.submitted
}

// awaitForm is form for tests that expect a submission: the POST reaches the
// server after NavigateAndFill returns, and on a slow runner (Windows CI)
// that can be later than the first read. It gives up after a few seconds so a
// missing submission still fails on the assertion, not here.
func (s *optOutSite) awaitForm() map[string]string {
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if f := s.form(); f != nil {
			return f
		}
		time.Sleep(25 * time.Millisecond)
	}
	return s.form()
}

const optOutForm = `<html><body><form method="post" action="/">
<input name="email"><input name="first_name"><input name="last_name">
<select name="state"><option value="">-</option><option value="CA">California</option></select>
<input type="text" id="zz" placeholder="Your city">
<button type="submit">Submit</button></form></body></html>`

// chromeBrowser is requireChrome with the given config, a fuller profile and
// the test server's host allowed.
func chromeBrowser(t *testing.T, cfg BrowserConfig) *Browser {
	t.Helper()
	p := &config.Profile{FirstName: "Test", LastName: "User", Email: "test@example.com", State: "CA", City: "Sacramento"}
	b, err := New(cfg, p, []string{"127.0.0.1"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(b.Close)
	startOrSkip(t, b)
	return b
}

func chromeConfig(t *testing.T) BrowserConfig {
	cfg := DefaultConfig()
	cfg.Timeout = 30 * time.Second
	cfg.ScreenshotDir = t.TempDir()
	return cfg
}

func screenshots(t *testing.T, dir string) []string {
	t.Helper()
	entries, _ := os.ReadDir(dir)
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names
}

func TestNavigateAndFillSubmitsForm(t *testing.T) {
	cfg := chromeConfig(t)
	b := chromeBrowser(t, cfg)
	site := newOptOutSite(t, optOutForm)

	res, err := b.NavigateAndFill(site.URL, "acme", true)
	if err != nil {
		t.Fatalf("NavigateAndFill: %v (%+v)", err, res)
	}
	if !res.Success || !res.SubmitAttempted || res.CaptchaFound {
		t.Fatalf("result = %+v", res)
	}
	got := site.awaitForm()
	if got["email"] != "test@example.com" || got["first_name"] != "Test" || got["last_name"] != "User" || got["state"] != "CA" {
		t.Errorf("submitted form = %v", got)
	}
	if shots := screenshots(t, cfg.ScreenshotDir); len(shots) != 2 {
		t.Errorf("screenshots = %v, want filled + submitted", shots)
	}
}

// The answer lands while the page is being captured, which used to lose the
// screenshot of the submitted form.
func TestSubmittedScreenshotSurvivesSlowAnswer(t *testing.T) {
	cfg := chromeConfig(t)
	b := chromeBrowser(t, cfg)
	site := newOptOutSite(t, optOutForm)
	site.answerAfter = quietPeriod

	if _, err := b.NavigateAndFill(site.URL, "acme", true); err != nil {
		t.Fatal(err)
	}
	if shots := screenshots(t, cfg.ScreenshotDir); len(shots) != 2 {
		t.Errorf("screenshots = %v, want filled + submitted", shots)
	}
}

// An alert() on load used to block every later evaluate until the timeout.
func TestNavigateAndFillClosesDialogs(t *testing.T) {
	cfg := chromeConfig(t)
	cfg.Timeout = 10 * time.Second
	if os.Getenv("GITHUB_ACTIONS") == "true" {
		// a shared runner: Windows Chrome took over 10s to close the dialog and detect the captcha
		cfg.Timeout = 60 * time.Second
	}
	b := chromeBrowser(t, cfg)
	site := newOptOutSite(t, strings.Replace(optOutForm, "<body>",
		`<body><script>alert("Cookies!");</script>`, 1))

	res, err := b.NavigateAndFill(site.URL, "acme", true)
	if err != nil || !res.Success {
		t.Fatalf("NavigateAndFill: %+v, %v", res, err)
	}
	if got := site.awaitForm(); got["email"] != "test@example.com" {
		t.Errorf("submitted form = %v", got)
	}
}

// One Browser fills several forms in a row, as `delistd fill --pending` does.
func TestNavigateAndFillReusesBrowser(t *testing.T) {
	b := chromeBrowser(t, chromeConfig(t))
	for i := 0; i < 2; i++ {
		site := newOptOutSite(t, optOutForm)
		res, err := b.NavigateAndFill(site.URL, "acme", true)
		if err != nil || !res.Success {
			t.Fatalf("fill #%d: %+v, %v", i+1, res, err)
		}
	}
}

func TestNavigateAndFillWithoutSubmit(t *testing.T) {
	b := chromeBrowser(t, chromeConfig(t))
	site := newOptOutSite(t, optOutForm)
	res, err := b.NavigateAndFill(site.URL, "acme", false)
	if err != nil || !res.Success || res.SubmitAttempted || len(res.FieldsFilled) == 0 {
		t.Errorf("result = %+v, %v", res, err)
	}
	if site.form() != nil {
		t.Error("form submitted without autoSubmit")
	}
}

func TestNavigateAndFillNoForm(t *testing.T) {
	b := chromeBrowser(t, chromeConfig(t))
	site := newOptOutSite(t, `<html><body><p>Email privacy@acme.example to opt out.</p></body></html>`)
	res, err := b.NavigateAndFill(site.URL, "acme", true)
	if err != nil || res.Success || res.SubmitAttempted {
		t.Errorf("result = %+v, %v", res, err)
	}
}

func TestNavigateAndFillBlockingCaptcha(t *testing.T) {
	gate := `<html><head><title>Just a moment...</title></head><body>Checking your browser</body></html>`

	cfg := chromeConfig(t)
	b := chromeBrowser(t, cfg)
	res, err := b.NavigateAndFill(newOptOutSite(t, gate).URL, "acme", true)
	if err != nil || !res.CaptchaFound || !strings.Contains(res.ErrorMessage, "Blocking CAPTCHA") {
		t.Errorf("result = %+v, %v", res, err)
	}
	if len(screenshots(t, cfg.ScreenshotDir)) != 1 {
		t.Error("no screenshot of the CAPTCHA gate")
	}

	b.config.WaitForUser = true
	b.config.WaitCallback = func() error { return errors.New("user pressed q") }
	if res, err := b.NavigateAndFill(newOptOutSite(t, gate).URL, "acme", true); err == nil || !strings.Contains(res.ErrorMessage, "user cancelled") {
		t.Errorf("cancelled wait: %+v, %v", res, err)
	}
}

// The reCAPTCHA appears once the email is typed, so it's a form-level
// CAPTCHA rather than a gate in front of the form.
const captchaForm = `<html><body><form method="post" action="/">
<input name="email" oninput="if(!document.querySelector('.g-recaptcha')){var d=document.createElement('div');d.className='g-recaptcha';this.form.appendChild(d)}">
<button type="submit">Submit</button></form></body></html>`

func TestNavigateAndFillFormCaptcha(t *testing.T) {
	b := chromeBrowser(t, chromeConfig(t))
	res, err := b.NavigateAndFill(newOptOutSite(t, captchaForm).URL, "acme", true)
	if err != nil || !res.CaptchaFound || res.SubmitAttempted || !strings.Contains(res.ErrorMessage, "form filled") {
		t.Errorf("result = %+v, %v", res, err)
	}

	// With --wait, the user solves it and the form is submitted.
	solved := false
	b.config.WaitForUser = true
	b.config.WaitCallback = func() error { solved = true; return nil }
	site := newOptOutSite(t, captchaForm)
	res, err = b.NavigateAndFill(site.URL, "acme", true)
	if err != nil || !solved || !res.Success || !res.SubmitAttempted {
		t.Errorf("after solving: %+v, %v", res, err)
	}
	if site.awaitForm()["email"] != "test@example.com" {
		t.Errorf("submitted form = %v", site.form())
	}

	b.config.WaitCallback = func() error { return errors.New("gave up") }
	if res, err := b.NavigateAndFill(newOptOutSite(t, captchaForm).URL, "acme", true); err == nil || !strings.Contains(res.ErrorMessage, "user cancelled") {
		t.Errorf("cancelled form captcha: %+v, %v", res, err)
	}
}

func TestNavigateAndFillUnreachable(t *testing.T) {
	cfg := chromeConfig(t)
	cfg.Timeout = 10 * time.Second
	b := chromeBrowser(t, cfg)
	if res, err := b.NavigateAndFill("http://127.0.0.1:1/optout", "acme", true); err == nil || res.ErrorMessage == "" {
		t.Errorf("unreachable: %+v, %v", res, err)
	}
	if res, err := b.NavigateAndFill("http://[::1", "acme", true); err == nil || !strings.Contains(res.ErrorMessage, "invalid URL") {
		t.Errorf("bad URL: %+v, %v", res, err)
	}
}

// A dead browser context is an error, not "no CAPTCHA".
func TestDetectCaptchaContextError(t *testing.T) {
	b := requireChrome(t)
	defer b.Close()
	ctx, cancel := context.WithCancel(b.ctx)
	cancel()
	if _, err := b.detectCaptcha(ctx); err == nil {
		t.Error("detectCaptcha on a cancelled context returned no error")
	}
}

// A site that cannot be reached is reported with the reason, and the browser
// stays usable for the next form.
func TestNavigateAndFillReportsAnUnreachableSite(t *testing.T) {
	b := chromeBrowser(t, chromeConfig(t))
	closed := httptest.NewServer(http.NotFoundHandler())
	url := closed.URL
	closed.Close()

	res, err := b.NavigateAndFill(url, "acme", false)
	if err == nil || res.Success || !strings.Contains(res.ErrorMessage, "navigation failed") {
		t.Fatalf("result = %+v, err = %v", res, err)
	}
	site := newOptOutSite(t, optOutForm)
	if res, err := b.NavigateAndFill(site.URL, "acme", false); err != nil || !res.Success {
		t.Fatalf("browser unusable after a failed navigation: %+v, %v", res, err)
	}
}

// An allowed URL that redirects off the list must not get the profile typed in.
func TestNavigateAndFillStopsAfterRedirectOffList(t *testing.T) {
	b := chromeBrowser(t, chromeConfig(t))
	evil := newOptOutSite(t, optOutForm)
	offList := strings.Replace(evil.URL, "127.0.0.1", "localhost", 1) // not in the allowlist
	start := httptest.NewServer(http.RedirectHandler(offList, http.StatusFound))
	t.Cleanup(start.Close)

	res, err := b.NavigateAndFill(start.URL, "acme", true)
	if err == nil || res.Success || len(res.FieldsFilled) > 0 || evil.form() != nil {
		t.Fatalf("filled after redirect: %+v, %v", res, err)
	}
}

func TestShootToleratesAFailedScreenshot(t *testing.T) {
	cfg := chromeConfig(t)
	cfg.ScreenshotDir = filepath.Join(t.TempDir(), "file-not-dir")
	if err := os.WriteFile(cfg.ScreenshotDir, nil, 0o600); err != nil { // a file where the directory should be
		t.Fatal(err)
	}
	b := chromeBrowser(t, cfg)
	site := newOptOutSite(t, optOutForm)
	res, err := b.NavigateAndFill(site.URL, "acme", false)
	if err != nil || !res.Success {
		t.Fatalf("a screenshot that cannot be saved must not fail the fill: %+v, %v", res, err)
	}
}

func TestFillDoesNotOverwriteClaimedField(t *testing.T) {
	b := chromeBrowser(t, chromeConfig(t))
	b.profile.Address, b.profile.ZipCode = "1 Main St", "95814"
	site := newOptOutSite(t, `<html><body><form method="post" action="/">
<input name="email_address"><input name="street_address"><input name="zip_code">
<button type="submit">Submit</button></form></body></html>`)
	if _, err := b.NavigateAndFill(site.URL, "acme", true); err != nil {
		t.Fatal(err)
	}
	got := site.awaitForm()
	if got["email_address"] != "test@example.com" || got["street_address"] != "1 Main St" {
		t.Errorf("submitted %v, want email in email_address and the street in street_address", got)
	}
}

func TestNavigateAndFillRefusesPlainHTTPAndEmptyAllowlist(t *testing.T) {
	plainHTTPOK = false
	t.Cleanup(func() { plainHTTPOK = true })
	b, _ := New(DefaultConfig(), testProfile(), []string{"broker.example.com"})
	defer b.Close()
	if _, err := b.NavigateAndFill("http://broker.example.com/optout", "x", false); err == nil || !strings.Contains(err.Error(), "https") {
		t.Errorf("http URL: err = %v", err)
	}
	b.SetAllowedDomains(nil)
	if _, err := b.NavigateAndFill("https://broker.example.com/optout", "x", false); err == nil || !strings.Contains(err.Error(), "no broker domains") {
		t.Errorf("empty allowlist: err = %v", err)
	}
}
