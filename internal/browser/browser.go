// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package browser

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"sync"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/remote"

	"github.com/drumandbytes/delistd/internal/config"
)

// Browser is one Chrome session, started on first use and kept for every page
// after, as `delistd fill --pending` fills several forms in a row.
type Browser struct {
	config         BrowserConfig
	profile        *config.Profile
	allowedDomains []string

	// the allocator launches or attaches to Chrome; ctx is the browser's own
	// lifetime, which the first action must run on (see start)
	allocCtx    context.Context
	allocCancel context.CancelFunc
	ctx         context.Context
	cancel      context.CancelFunc

	closeOnce sync.Once

	dialogsHandled bool // closeDialog is listening on ctx

	handoffFile string // set while the web UI may show this page (offerHandoff)
}

// extraAllocatorOptions is appended to every launch. Tests use it to run Chrome
// without its sandbox on CI runners that cannot provide one.
var extraAllocatorOptions []chromedp.ExecAllocatorOption

// New prepares a Browser; Chrome itself starts on the first page. A non-empty
// allowedDomains limits the hosts NavigateAndFill visits and fills with personal
// data (matchesAllowedDomain); empty refuses every URL.
func New(cfg BrowserConfig, profile *config.Profile, allowedDomains []string) (*Browser, error) {
	// an explicit Chrome path means "launch that one", whatever the environment says
	if cfg.RemoteURL == "" && cfg.ExecutablePath == "" {
		cfg.RemoteURL = os.Getenv(config.ChromeURLEnv)
	}
	allocCtx, allocCancel := newAllocator(cfg)
	ctx, cancel := newPageContext(allocCtx, cfg)
	return &Browser{
		config: cfg, profile: profile, allowedDomains: allowedDomains,
		allocCtx: allocCtx, allocCancel: allocCancel, ctx: ctx, cancel: cancel,
	}, nil
}

// newPageContext is the context of the browser's tab. In a remote Chrome the tab
// gets a browser context of its own, which Chrome disposes of when the
// connection drops: a killed process (Ctrl+C at a CAPTCHA) would otherwise
// leave its tab, with the filled form and cookies, in the sidecar for good.
func newPageContext(allocCtx context.Context, cfg BrowserConfig) (context.Context, context.CancelFunc) {
	if cfg.RemoteURL != "" {
		return chromedp.NewContext(allocCtx, chromedp.WithNewBrowserContext())
	}
	return chromedp.NewContext(allocCtx)
}

// newAllocator attaches to a remote Chrome (a container, say) or sets up a local
// launch. A remote browser takes no launch flags, so start applies the user agent
// and window size over the protocol instead.
func newAllocator(cfg BrowserConfig) (context.Context, context.CancelFunc) {
	root := context.Background()
	if cfg.RemoteURL != "" {
		return remote.NewAllocator(root, cfg.RemoteURL)
	}
	opts := []chromedp.ExecAllocatorOption{
		chromedp.NoFirstRun,
		chromedp.NoDefaultBrowserCheck,
		chromedp.DisableGPU,
		// the profile is temporary, so keep it out of the system keychain; without a
		// login keychain (a changed HOME) macOS offers to reset it
		chromedp.Flag("use-mock-keychain", true),
		chromedp.Flag("password-store", "basic"),
		chromedp.WindowSize(cfg.WindowWidth, cfg.WindowHeight),
		chromedp.UserAgent(cfg.UserAgent),
	}
	if cfg.Headless {
		opts = append(opts, chromedp.Headless)
	}
	opts = append(opts, extraAllocatorOptions...) // after the defaults, so tests can override them
	if cfg.ExecutablePath != "" {
		opts = append(opts, chromedp.ExecPath(cfg.ExecutablePath))
	}
	return chromedp.NewExecAllocator(root, opts...)
}

// start connects to or launches Chrome. The first Run's context owns the
// browser, so it has to be b.ctx and not a per-call timeout context, which
// would close Chrome when the call returned. Calling it again is harmless:
// later runs reuse the connection and re-apply the same emulation.
func (b *Browser) start() error {
	var setup []chromedp.Action[chromedp.Void]
	if b.config.RemoteURL != "" {
		setup = append(setup,
			chromedp.Func(func(ctx context.Context, t *chromedp.Target) error {
				_, err := cdp.Call(ctx, t, emulation.SetUserAgentOverride, emulation.SetUserAgentOverrideParams{UserAgent: b.config.UserAgent})
				return err
			}),
			chromedp.EmulateViewport(int64(b.config.WindowWidth), int64(b.config.WindowHeight)))
	}
	err := b.attach(setup)
	if errors.Is(err, errStartTimeout) {
		// Chrome sometimes launches but never answers the attach (seen on macOS
		// runners, where it blocked for minutes). A fresh process usually comes up.
		b.restartChrome()
		err = b.attach(setup)
	}
	if err != nil {
		if b.config.RemoteURL == "" && config.InContainer() {
			return fmt.Errorf("%w (this image has no browser: set %s to a Chrome DevTools endpoint, see docs/docker.md)", err, config.ChromeURLEnv)
		}
		return err
	}
	if !b.dialogsHandled {
		if err := chromedp.Listen(b.ctx, b.closeDialog); err != nil {
			return err
		}
		b.dialogsHandled = true
	}
	return nil
}

var errStartTimeout = errors.New("browser did not answer in time")

// attach runs the setup actions on b.ctx, which also launches or connects to
// Chrome. chromedp has no deadline of its own for that step, and a timeout
// context would close Chrome when it ended, so the wait is bounded here.
func (b *Browser) attach(setup []chromedp.Action[chromedp.Void]) error {
	ctx := b.ctx
	done := make(chan error, 1)
	go func() { done <- chromedp.Do(ctx, setup...) }()
	select {
	case err := <-done:
		return err
	case <-time.After(b.config.Timeout):
		return fmt.Errorf("%w (waited %s)", errStartTimeout, b.config.Timeout)
	}
}

// restartChrome drops a Chrome that never answered and gives the Browser a new
// context on the same allocator.
func (b *Browser) restartChrome() {
	old := b.ctx
	done := make(chan struct{})
	go func() {
		_ = chromedp.Cancel(old)
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(closeWait):
	}
	b.ctx, b.cancel = newPageContext(b.allocCtx, b.config)
}

// closeDialog accepts every alert, confirm, prompt and beforeunload. An open
// dialog blocks every later evaluate on the page until the call times out.
func (b *Browser) closeDialog(ev any) {
	e, ok := ev.(*page.EventJavascriptDialogOpening)
	if !ok {
		return
	}
	log.Printf("browser: accepting a JavaScript %s dialog: %q", e.Type, e.Message)
	// a listener must not send commands itself (chromedp.Listen)
	go func() {
		ctx, cancel := context.WithTimeout(b.ctx, 10*time.Second)
		defer cancel()
		_, _ = chromedp.Call(ctx, page.HandleJavaScriptDialog, page.HandleJavaScriptDialogParams{Accept: true})
	}()
}

// SetAllowedDomains replaces the allowlist, for a caller that narrows it to
// the broker behind each URL.
func (b *Browser) SetAllowedDomains(domains []string) { b.allowedDomains = domains }

// closeWait bounds how long Close waits for Chrome to exit.
const closeWait = 5 * time.Second

// Close shuts Chrome down and waits (bounded) for it to exit, so its temp
// user-data-dir, with cookies and form state, is gone before we return.
// chromedp.Cancel does the waiting; the context's own cancel func is not called
// after it, because that waits on the same one-shot signal and would hang.
func (b *Browser) Close() {
	b.closeOnce.Do(func() {
		b.withdrawHandoff()
		done := make(chan struct{})
		go func() {
			_ = chromedp.Cancel(b.ctx)
			close(done)
		}()
		select {
		case <-done:
		case <-time.After(closeWait):
		}
		if b.allocCancel != nil {
			b.allocCancel() // kills a Chrome that did not exit in time
		}
	})
}
