// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package browser

import (
	"context"
	"fmt"
	"log"
	"net/url"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
)

const (
	dynamicContentWait = 2 * time.Second // most a page gets to build itself after loading
	afterFillWait      = time.Second
	afterSubmitWait    = 2 * time.Second
	screenshotTimeout  = 5 * time.Second
)

// NavigateAndFill opens url, fills the form it finds with the profile and, if
// autoSubmit, submits it. It stops for a CAPTCHA: a blocking one before the
// form, or one on the form itself, which is handled by waiting for a person
// when WaitForUser is set and otherwise reported in the result.
func (b *Browser) NavigateAndFill(pageURL string, brokerID string, autoSubmit bool) (*FormResult, error) {
	result := &FormResult{URL: pageURL, BrokerID: brokerID}

	// Form URLs can come from untrusted email, so personal data only goes to
	// known broker domains.
	if err := b.checkAllowed(pageURL); err != nil {
		result.ErrorMessage = err.Error()
		return result, err
	}

	// Chrome starts on b.ctx, not on the per-call timeout context below,
	// which would close it after one form.
	if err := b.start(); err != nil {
		result.ErrorMessage = fmt.Sprintf("browser failed to start: %v", err)
		return result, err
	}
	ctx, cancel := context.WithTimeout(b.ctx, b.config.Timeout)
	defer cancel()

	if err := chromedp.Do(ctx, chromedp.Navigate(pageURL)); err != nil {
		result.ErrorMessage = fmt.Sprintf("navigation failed: %v", err)
		return result, err
	}
	if err := chromedp.Do(ctx, chromedp.WaitReady("body")); err != nil {
		result.ErrorMessage = fmt.Sprintf("page load failed: %v", err)
		return result, err
	}
	b.settle(ctx, dynamicContentWait)

	// A CAPTCHA can sit in front of the form (a Cloudflare challenge, say).
	gate, err := b.detectCaptcha(ctx)
	if err != nil {
		result.ErrorMessage = fmt.Sprintf("captcha detection failed: %v", err)
		return result, err
	}
	if gate.IsCaptchaBlocking() {
		result.CaptchaFound, result.CaptchaType = true, gate.Type
		b.shoot(ctx, result, brokerID, "captcha_gate")
		if !b.canWaitForUser() {
			result.ErrorMessage = fmt.Sprintf("Blocking CAPTCHA detected: %s - use --wait flag to solve manually", gate.Type)
			return result, nil
		}
		if err := b.waitForUser(result, "Blocking CAPTCHA detected: "+gate.GetCaptchaDescription(), "Please solve the CAPTCHA in the browser window..."); err != nil {
			return result, err
		}
		b.settle(ctx, dynamicContentWait) // the page reacts to the solved CAPTCHA
	}

	// Redirects (3xx, meta refresh, JS) can land anywhere: re-check where the
	// page actually is before typing personal data into it.
	landed, err := chromedp.Run(ctx, chromedp.Location())
	if err != nil {
		result.ErrorMessage = fmt.Sprintf("reading page location failed: %v", err)
		return result, err
	}
	if err := b.checkAllowed(landed); err != nil {
		result.ErrorMessage = "redirected off the broker's site: " + err.Error()
		return result, err
	}

	fill := NewFormFiller(b.profile).Fill(ctx)
	result.FieldsFilled, result.FieldsMissing, result.FillErrors = fill.FilledFields, fill.MissingFields, fill.Errors
	b.settle(ctx, afterFillWait)

	// ... or on the form itself (reCAPTCHA next to the submit button)
	onForm, err := b.detectCaptcha(ctx)
	if err != nil {
		result.ErrorMessage = fmt.Sprintf("captcha detection failed: %v", err)
		return result, err
	}
	if onForm.IsCaptchaBlocking() {
		result.CaptchaFound, result.CaptchaType = true, onForm.Type
		b.shoot(ctx, result, brokerID, "filled_captcha") // the filled form and the CAPTCHA, for a person to review
		if !b.canWaitForUser() {
			result.ErrorMessage = fmt.Sprintf("CAPTCHA detected: %s - form filled, solve CAPTCHA and submit", onForm.Type)
			return result, nil
		}
		if err := b.waitForUser(result, "Form CAPTCHA detected: "+onForm.GetCaptchaDescription(), "Form has been pre-filled. Please solve the CAPTCHA..."); err != nil {
			return result, err
		}
		if autoSubmit {
			b.submit(ctx, result, brokerID, "submit failed after CAPTCHA")
		}
		return result, nil
	}

	b.shoot(ctx, result, brokerID, "filled")

	filledSomething := len(result.FieldsFilled) > 0 && len(result.FillErrors) == 0
	switch {
	case autoSubmit && filledSomething && !result.CaptchaFound: // a CAPTCHA a person solved is left for them to submit
		b.submit(ctx, result, brokerID, "submit failed")
	case filledSomething:
		result.Success = true
	}
	// a real error while filling (the browser died mid-fill, say) must not be
	// hidden behind Success just because another field went in first
	if len(result.FillErrors) > 0 && result.ErrorMessage == "" {
		result.ErrorMessage = fmt.Sprintf("field fill errors: %s", strings.Join(result.FillErrors, "; "))
	}
	return result, nil
}

// plainHTTPOK lets tests drive httptest servers; production only fills https pages.
var plainHTTPOK bool

// checkAllowed demands https and a host on the allowlist. An empty list
// refuses everything: personal data never goes to an unvetted page.
func (b *Browser) checkAllowed(rawURL string) error {
	u, err := url.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("invalid URL: %w", err)
	}
	if !plainHTTPOK {
		if err := requireHTTPS(u); err != nil {
			return err
		}
	}
	if len(b.allowedDomains) == 0 {
		return fmt.Errorf("no broker domains allowed for %s", rawURL)
	}
	ok, domain, err := matchesAllowedDomain(rawURL, b.allowedDomains)
	if err != nil {
		return fmt.Errorf("invalid URL: %w", err)
	}
	if !ok {
		return fmt.Errorf("URL domain not in known broker list: %s", domain)
	}
	return nil
}

func (b *Browser) canWaitForUser() bool { return b.config.WaitForUser && b.config.WaitCallback != nil }

// waitForUser tells the person what is blocking and blocks in the callback
// until they say they are done.
func (b *Browser) waitForUser(result *FormResult, what, ask string) error {
	fmt.Printf("⚠️  %s\n", what)
	if !RemoteConfigured() { // a remote Chrome has no window; the callback says where to go
		fmt.Printf("   %s\n", ask)
	}
	if u, err := url.Parse(result.URL); err == nil && b.offerHandoff(u.Hostname()) {
		defer b.withdrawHandoff()
	}
	if err := b.config.WaitCallback(); err != nil {
		result.ErrorMessage = fmt.Sprintf("user cancelled: %v", err)
		return err
	}
	return nil
}

// shoot saves a screenshot when a directory is configured and keeps its name
// on the result.
func (b *Browser) shoot(ctx context.Context, result *FormResult, brokerID, suffix string) {
	if b.config.ScreenshotDir == "" {
		return
	}
	result.ScreenshotPath, _ = b.takeScreenshot(ctx, brokerID, suffix)
}

// submit clicks the form's submit control and notes the outcome; failure is
// recorded in the result's message, with prefix saying which submit it was.
func (b *Browser) submit(ctx context.Context, result *FormResult, brokerID, prefix string) {
	if err := b.submitForm(ctx); err != nil {
		result.ErrorMessage = fmt.Sprintf("%s: %v", prefix, err)
		return
	}
	result.SubmitAttempted, result.Success = true, true
	b.settle(ctx, afterSubmitWait)
	if b.config.ScreenshotDir != "" {
		b.shootSubmitted(ctx, brokerID)
	}
}

// shootSubmitted saves the page after a submit. When the broker answers slowly
// the result page can replace the form mid-capture, and Chrome then fails the
// capture or never answers it, so each try is bounded and a lost one repeated.
func (b *Browser) shootSubmitted(ctx context.Context, brokerID string) {
	var err error
	for range 3 {
		tryCtx, cancel := context.WithTimeout(ctx, screenshotTimeout)
		_, err = b.takeScreenshot(tryCtx, brokerID, "submitted")
		cancel()
		if err == nil || ctx.Err() != nil {
			break
		}
		b.settle(ctx, afterSubmitWait)
	}
	if err != nil {
		log.Printf("browser: no screenshot after submitting the form for %s: %v", brokerID, err)
	}
}
