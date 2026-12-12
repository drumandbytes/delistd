// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package browser

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

// confirmHandler returns a handler that trusts srv's host and talks to its
// self-signed TLS server (the real client refuses loopback).
func confirmHandler(t *testing.T, srv *httptest.Server) *ConfirmationHandler {
	t.Helper()
	h := NewConfirmationHandler([]string{hostOnly(t, srv.URL)})
	h.client = &http.Client{Transport: srv.Client().Transport}
	return h
}

func TestClickConfirmationLinkDomainAndURLValidation(t *testing.T) {
	var hits int32
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
	}))
	defer srv.Close()
	h := NewConfirmationHandler([]string{"broker.example"})
	h.client = &http.Client{Transport: srv.Client().Transport}

	res, err := h.ClickConfirmationLink(srv.URL+"/confirm", true)
	if err == nil || !strings.Contains(err.Error(), "not a known broker domain") || res.ErrorMessage == "" || res.Success {
		t.Errorf("unknown domain: %+v, %v", res, err)
	}
	if hits != 0 {
		t.Errorf("a disallowed domain was contacted %d times", hits)
	}

	if res, err := h.ClickConfirmationLink("https://[::1/x", true); err == nil || res.ErrorMessage == "" {
		t.Errorf("unparseable url with validation: %+v, %v", res, err)
	}
	if res, err := h.ClickConfirmationLink("https://bad host/x", false); err == nil || !strings.Contains(res.ErrorMessage, "failed to create request") {
		t.Errorf("malformed url: %+v, %v", res, err)
	}
	if ok, _, err := h.ValidateDomain("https://sub.broker.example/x"); err != nil || !ok {
		t.Errorf("subdomain of a broker domain refused: %v %v", ok, err)
	}
}

func TestClickConfirmationLinkRedirectRules(t *testing.T) {
	t.Run("loop stops at the redirect cap", func(t *testing.T) {
		var hits int32
		srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			atomic.AddInt32(&hits, 1)
			http.Redirect(w, r, r.URL.Path+"x", http.StatusFound) //nolint:gosec // test redirect target is a fixed local URL
		}))
		defer srv.Close()
		res, err := confirmHandler(t, srv).ClickConfirmationLink(srv.URL+"/a", true)
		if err == nil || !strings.Contains(err.Error(), "too many redirects") || res.Success {
			t.Fatalf("got %+v, %v", res, err)
		}
		if got := atomic.LoadInt32(&hits); got > maxRedirects+1 {
			t.Errorf("followed %d requests, cap is %d", got, maxRedirects)
		}
	})

	t.Run("downgrade to http is refused", func(t *testing.T) {
		srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "http://"+strings.TrimPrefix(r.Host, "https://")+"/plain", http.StatusFound) //nolint:gosec // test redirect target is a fixed local URL
		}))
		defer srv.Close()
		res, err := confirmHandler(t, srv).ClickConfirmationLink(srv.URL+"/a", true)
		if err == nil || !strings.Contains(err.Error(), "https") || res.Success {
			t.Fatalf("got %+v, %v", res, err)
		}
	})

	t.Run("hops are recorded in order", func(t *testing.T) {
		srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/a":
				http.Redirect(w, r, "/b", http.StatusFound)
			case "/b":
				http.Redirect(w, r, "/c", http.StatusFound)
			default:
				_, _ = w.Write([]byte("Your opt-out is complete: you have been unsubscribed."))
			}
		}))
		defer srv.Close()
		res, err := confirmHandler(t, srv).ClickConfirmationLink(srv.URL+"/a", true)
		if err != nil || !res.Success {
			t.Fatalf("got %+v, %v", res, err)
		}
		want := []string{srv.URL + "/a", srv.URL + "/b", srv.URL + "/c"}
		if strings.Join(res.RedirectPath, " ") != strings.Join(want, " ") {
			t.Errorf("RedirectPath = %v, want %v", res.RedirectPath, want)
		}
	})
}

func TestClickConfirmationLinkJudgesThePage(t *testing.T) {
	for name, tc := range map[string]struct {
		status  int
		body    string
		success bool
		status2 string
	}{
		"expired link on a 200": {200, "Sorry, this link expired.", false, "Link expired"},
		"not found":             {404, "nothing here", false, "Link not found (404)"},
		"server error":          {503, "try later", false, "Server error"},
		"bare 200":              {200, "<html>welcome</html>", false, "Unknown status"},
		"success":               {200, "Thank you, your request was confirmed", true, "Confirmation successful"},
	} {
		t.Run(name, func(t *testing.T) {
			srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()
			h := confirmHandler(t, srv)
			res, err := h.ClickConfirmationLink(srv.URL+"/c", true)
			if err != nil {
				t.Fatal(err)
			}
			if res.Success != tc.success || res.StatusCode != tc.status {
				t.Fatalf("got %+v", res)
			}
			if !tc.success && !strings.Contains(res.ErrorMessage, "may have failed") {
				t.Errorf("ErrorMessage = %q", res.ErrorMessage)
			}
			if got := h.ExtractConfirmationStatus(res); got != tc.status2 {
				t.Errorf("status text = %q, want %q", got, tc.status2)
			}
		})
	}
}

func TestClickConfirmationLinkCapsTheBody(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(strings.Repeat("a", maxConfirmBytes*2)))
	}))
	defer srv.Close()
	res, err := confirmHandler(t, srv).ClickConfirmationLink(srv.URL+"/c", true)
	if err != nil || len(res.ResponseBody) != maxConfirmBytes {
		t.Fatalf("body len = %d, err = %v", len(res.ResponseBody), err)
	}
}

func TestDialPublicOnly(t *testing.T) {
	if err := dialPublicOnly("tcp", "no-port", nil); err == nil {
		t.Error("address without a port accepted")
	}
	if err := dialPublicOnly("tcp", "10.0.0.1:443", nil); err == nil || !strings.Contains(err.Error(), "10.0.0.1") {
		t.Errorf("private address: %v", err)
	}
	if err := dialPublicOnly("tcp", "93.184.216.34:443", nil); err != nil {
		t.Errorf("public address refused: %v", err)
	}
}

func TestMustCIDRPanicsOnGarbage(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("mustCIDR accepted garbage")
		}
	}()
	mustCIDR("not-a-cidr")
}

func TestCaptchaDescriptionsAreDistinct(t *testing.T) {
	seen := map[string]string{}
	for _, typ := range []string{CaptchaTypeRecaptchaV2, CaptchaTypeRecaptchaV3, CaptchaTypeHCaptcha, CaptchaTypeTurnstile,
		CaptchaTypeFunCaptcha, CaptchaTypeCloudflare, CaptchaTypeImageCaptcha, CaptchaTypeTextCaptcha, CaptchaTypeUnknown} {
		d := CaptchaInfo{Found: true, Type: typ}.GetCaptchaDescription()
		if d == "" {
			t.Errorf("%s: empty description", typ)
		}
		if prev, dup := seen[d]; dup && typ != CaptchaTypeUnknown {
			t.Errorf("%s and %s share a description", typ, prev)
		}
		seen[d] = typ
	}
}
