// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package browser

import (
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"syscall"
	"time"
)

// ConfirmationResult is what came of opening a confirmation link.
type ConfirmationResult struct {
	Success      bool
	URL          string
	FinalURL     string
	StatusCode   int
	ResponseBody string
	ErrorMessage string
	RedirectPath []string
}

// ConfirmationHandler opens the confirmation links brokers email, and only
// those on a known broker domain.
type ConfirmationHandler struct {
	client        *http.Client
	brokerDomains []string
}

const (
	maxRedirects    = 10
	maxConfirmBytes = 64 * 1024
)

var errTooManyRedirects = errors.New("too many redirects")

// NewConfirmationHandler trusts brokerDomains and their subdomains. Its client
// only connects to public addresses, whatever a name resolves to, and skips
// any proxy (one on localhost would trip that check).
func NewConfirmationHandler(brokerDomains []string) *ConfirmationHandler {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	transport.DialContext = (&net.Dialer{Timeout: 30 * time.Second, Control: dialPublicOnly}).DialContext
	return &ConfirmationHandler{
		client:        &http.Client{Timeout: 30 * time.Second, Transport: transport},
		brokerDomains: brokerDomains,
	}
}

// dialPublicOnly refuses a connection to a private, local or otherwise
// non-public address, after DNS, so a broker name can't be pointed inside.
func dialPublicOnly(_, address string, _ syscall.RawConn) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return err
	}
	if !publicIP(net.ParseIP(host)) {
		return fmt.Errorf("private and local destinations are not allowed: %s", host)
	}
	return nil
}

func requireHTTPS(u *url.URL) error {
	if u.Scheme != "https" {
		return fmt.Errorf("only https confirmation links are opened, not %q", u.Scheme)
	}
	return nil
}

// ValidateDomain reports whether the URL is on a known broker domain.
func (h *ConfirmationHandler) ValidateDomain(confirmURL string) (bool, string, error) {
	return matchesAllowedDomain(confirmURL, h.brokerDomains)
}

// ClickConfirmationLink GETs the link as a browser would and judges the page.
// Every redirect hop is checked against the broker domains, validateDomain or
// not, so an open redirect cannot carry the token to a third party.
func (h *ConfirmationHandler) ClickConfirmationLink(confirmURL string, validateDomain bool) (*ConfirmationResult, error) {
	result := &ConfirmationResult{URL: confirmURL, RedirectPath: []string{confirmURL}}
	fail := func(err error, format string, args ...any) (*ConfirmationResult, error) {
		result.ErrorMessage = fmt.Sprintf(format, args...)
		return result, err
	}

	if validateDomain {
		ok, domain, err := h.ValidateDomain(confirmURL)
		if err != nil {
			return fail(err, "%v", err)
		}
		if !ok {
			err := fmt.Errorf("domain %s is not a known broker domain", domain)
			return fail(err, "%v", err)
		}
	}

	req, err := http.NewRequest(http.MethodGet, confirmURL, nil)
	if err != nil {
		return fail(err, "failed to create request: %v", err)
	}
	if err := requireHTTPS(req.URL); err != nil {
		return fail(err, "%v", err)
	}
	for k, v := range map[string]string{
		"User-Agent":      "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
		"Accept":          "text/html,application/xhtml+xml,application/xml;q=0.9,image/webp,*/*;q=0.8",
		"Accept-Language": "en-US,en;q=0.5",
		"Connection":      "keep-alive",
	} {
		req.Header.Set(k, v)
	}

	// a copy, so concurrent clicks do not share one redirect log
	var hops []string
	client := *h.client
	client.CheckRedirect = func(next *http.Request, via []*http.Request) error {
		if len(via) >= maxRedirects {
			return errTooManyRedirects
		}
		ok, domain, err := matchesAllowedDomain(next.URL.String(), h.brokerDomains)
		if err != nil {
			return fmt.Errorf("redirect validation failed: %w", err)
		}
		if !ok {
			return fmt.Errorf("redirect to disallowed domain %s blocked", domain)
		}
		if err := requireHTTPS(next.URL); err != nil {
			return err
		}
		hops = append(hops, next.URL.String())
		return nil
	}

	resp, err := client.Do(req)
	if err != nil {
		return fail(err, "request failed: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	result.StatusCode, result.FinalURL = resp.StatusCode, resp.Request.URL.String()
	result.RedirectPath = append(result.RedirectPath, hops...)

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxConfirmBytes))
	if err != nil {
		return fail(err, "failed to read response: %v", err)
	}
	result.ResponseBody = string(body)
	result.Success = confirmationSucceeded(resp.StatusCode, result.ResponseBody)
	if !result.Success {
		result.ErrorMessage = fmt.Sprintf("confirmation may have failed (status %d)", resp.StatusCode)
	}
	return result, nil
}

// what a page says when the link did not work; checked before the success
// phrases, because "failed" and "thank you" can share a page and a wrongly
// confirmed removal is worse than a retried one
var failurePhrases = []string{
	"link expired", "link invalid", "already confirmed", "error occurred",
	"something went wrong", "could not", "unable to", "failed",
}

var successPhrases = []string{
	"successfully", "confirmed", "verification complete", "verified", "opt-out complete",
	"removal complete", "request received", "request confirmed", "thank you", "has been removed",
	"been deleted", "been processed", "unsubscribed", "opted out",
}

// confirmationSucceeded judges a response: a 2xx or 3xx status is needed; a
// failure phrase rules it out; only a success phrase confirms it. A bare 200
// is often a captcha, login or "link no longer valid" page, so it is not.
func confirmationSucceeded(status int, body string) bool {
	if status < 200 || status >= 400 {
		return false
	}
	text := strings.ToLower(body)
	if containsAny(text, failurePhrases) {
		return false
	}
	return containsAny(text, successPhrases)
}

// ExtractConfirmationStatus summarises a failed confirmation for a person.
func (h *ConfirmationHandler) ExtractConfirmationStatus(result *ConfirmationResult) string {
	if result.Success {
		return "Confirmation successful"
	}
	text := strings.ToLower(result.ResponseBody)
	switch {
	case strings.Contains(text, "expired"):
		return "Link expired"
	case strings.Contains(text, "already"):
		return "Already confirmed/processed"
	case strings.Contains(text, "invalid"):
		return "Invalid link"
	case result.StatusCode == http.StatusNotFound:
		return "Link not found (404)"
	case result.StatusCode >= 500:
		return "Server error"
	}
	return "Unknown status"
}

// ConfirmReport is what opening one confirmation link came to, shared by the
// CLI and the web UI so both settle the pipeline the same way.
type ConfirmReport struct {
	Domain string // the link's host, once it was checked
	Err    error  // the link was refused or the request failed; Result is nil when nothing was opened
	Result *ConfirmationResult
	Status string // for a person: "Confirmation successful", "Link expired" ...
	// Success: the page said it worked. Undecided: it said neither way, so the
	// request stays awaiting confirmation for a person to look at.
	Success, Undecided bool
}

// Confirm checks the link's domain (when validateDomain) and opens it.
func (h *ConfirmationHandler) Confirm(confirmURL string, validateDomain bool) ConfirmReport {
	var rep ConfirmReport
	if validateDomain {
		ok, domain, err := h.ValidateDomain(confirmURL)
		rep.Domain = domain
		switch {
		case err != nil:
			rep.Err = err
			return rep
		case !ok:
			rep.Err = fmt.Errorf("domain %s is not a known broker domain", domain)
			return rep
		}
	}
	res, err := h.ClickConfirmationLink(confirmURL, false) // checked just above
	rep.Result = res
	if err != nil {
		rep.Err = err
		return rep
	}
	rep.Status = h.ExtractConfirmationStatus(res)
	rep.Success = res.Success
	rep.Undecided = !res.Success && res.StatusCode < 300 && rep.Status == "Unknown status"
	return rep
}
