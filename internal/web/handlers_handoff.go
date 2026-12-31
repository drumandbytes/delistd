// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/drumandbytes/delistd/internal/browser"
	"github.com/drumandbytes/delistd/internal/config"
	"github.com/go-chi/chi/v5"
)

const (
	frameWait = 10 * time.Second // below the server's 15s WriteTimeout
	viewIdle  = 30 * time.Second // nobody asked for a frame: stop watching the page
)

// handoffViews holds the pages being watched, one connection per page however
// many tabs show it.
type handoffViews struct {
	mu   sync.Mutex
	open map[string]*handoffView
}

type handoffView struct {
	once sync.Once
	view *browser.View
	err  error
	idle *time.Timer
}

// get returns the page's view, attaching to it on first use.
func (v *handoffViews) get(id string) (*browser.View, error) {
	v.mu.Lock()
	e := v.open[id]
	if e == nil {
		e = &handoffView{}
		e.idle = time.AfterFunc(viewIdle, func() { v.dropEntry(id, e) })
		if v.open == nil {
			v.open = map[string]*handoffView{}
		}
		v.open[id] = e
	}
	e.idle.Reset(viewIdle)
	v.mu.Unlock()

	e.once.Do(func() { e.view, e.err = browser.OpenView(os.Getenv(config.ChromeURLEnv), id) })
	if e.err != nil {
		v.dropEntry(id, e)
	}
	return e.view, e.err
}

func (v *handoffViews) drop(id string) {
	v.mu.Lock()
	e := v.open[id]
	v.mu.Unlock()
	if e != nil {
		v.dropEntry(id, e)
	}
}

// dropEntry closes e. A late idle timer must not take a newer entry with it.
func (v *handoffViews) dropEntry(id string, e *handoffView) {
	v.mu.Lock()
	if v.open[id] == e {
		delete(v.open, id)
	}
	v.mu.Unlock()
	e.idle.Stop()
	e.once.Do(func() { e.err = context.Canceled }) // waits for an attach in progress
	if e.view != nil {
		e.view.Close()
	}
}

func (v *handoffViews) closeAll() {
	v.mu.Lock()
	ids := make([]string, 0, len(v.open))
	for id := range v.open {
		ids = append(ids, id)
	}
	v.mu.Unlock()
	for _, id := range ids {
		v.drop(id)
	}
}

// handleHandoff shows a page in the remote Chrome that waits for a person.
func (s *Server) handleHandoff(w http.ResponseWriter, r *http.Request) {
	waiting := browser.Handoffs(browser.HandoffDir(s.dataDir))
	data := map[string]interface{}{"Title": "Finish a form", "Waiting": waiting}
	if len(waiting) > 0 {
		current := waiting[0]
		if h, ok := browser.FindHandoff(browser.HandoffDir(s.dataDir), r.URL.Query().Get("page")); ok {
			current = h
		}
		data["Current"] = current
	}
	s.renderWithCSRF(w, r, "handoff.html", data)
}

// handoffView finds the view behind the URL's id. Only a page that waits right
// now can be watched, so both end when the CLI or the agent carries on.
func (s *Server) handoffView(w http.ResponseWriter, r *http.Request) (*browser.View, bool) {
	// Another site's page can't add this header without a CORS preflight, which
	// nothing here answers. Browsers leave Sec-Fetch-Site out on plain HTTP to a
	// LAN address, so it can only be checked when present.
	site := r.Header.Get("Sec-Fetch-Site")
	if r.Header.Get("X-Handoff") == "" || (site != "" && site != "same-origin") {
		http.Error(w, "Open the handoff page in your browser.", http.StatusForbidden)
		return nil, false
	}
	id := chi.URLParam(r, "id")
	if _, ok := browser.FindHandoff(browser.HandoffDir(s.dataDir), id); !ok {
		s.views.drop(id)
		http.Error(w, "This page is no longer waiting.", http.StatusGone)
		return nil, false
	}
	view, err := s.views.get(id)
	if errors.Is(err, browser.ErrPageGone) { // its process was killed
		browser.ForgetHandoff(browser.HandoffDir(s.dataDir), id)
		http.Error(w, "This page is no longer waiting.", http.StatusGone)
		return nil, false
	}
	if err != nil {
		http.Error(w, "The browser can't be reached.", http.StatusBadGateway)
		return nil, false
	}
	return view, true
}

func (s *Server) handleHandoffFrame(w http.ResponseWriter, r *http.Request) {
	view, ok := s.handoffView(w, r)
	if !ok {
		return
	}
	after, _ := strconv.ParseInt(r.URL.Query().Get("after"), 10, 64)
	ctx, cancel := context.WithTimeout(r.Context(), frameWait)
	defer cancel()
	img, seq, err := view.Frame(ctx, after, r.URL.Query().Get("file") == "1")
	if view.WantsFile() {
		w.Header().Set("X-Wants-File", "1")
	}
	switch {
	case err != nil:
		s.views.drop(chi.URLParam(r, "id"))
		if _, ok := s.handoffView(w, r); ok { // attaching again tells a closed page from a lost connection
			http.Error(w, "The browser can't be reached.", http.StatusBadGateway)
		}
	case img == nil:
		w.WriteHeader(http.StatusNoContent)
	default:
		w.Header().Set("Content-Type", "image/jpeg")
		w.Header().Set("X-Frame", strconv.FormatInt(seq, 10))
		_, _ = w.Write(img) //nolint:gosec // a JPEG screenshot, sent as image/jpeg
	}
}

func (s *Server) handleHandoffInput(w http.ResponseWriter, r *http.Request) {
	view, ok := s.handoffView(w, r)
	if !ok {
		return
	}
	limitFormBody(w, r)
	var in browser.ViewInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "Bad input", http.StatusBadRequest)
		return
	}
	if err := view.Send(in); err != nil {
		http.Error(w, "The page did not take that input.", http.StatusBadGateway)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleHandoffFile passes the request's body to the file field that waits. It
// goes from memory into the page and never touches the disk.
func (s *Server) handleHandoffFile(w http.ResponseWriter, r *http.Request) {
	view, ok := s.handoffView(w, r)
	if !ok {
		return
	}
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, browser.MaxUpload))
	if err != nil {
		http.Error(w, "The file is too large.", http.StatusRequestEntityTooLarge)
		return
	}
	name, err := url.PathUnescape(r.Header.Get("X-File-Name"))
	if err != nil || name == "" {
		name = "file"
	}
	if err := view.GiveFile(name, r.Header.Get("Content-Type"), data); err != nil {
		http.Error(w, "The page did not take the file.", http.StatusBadGateway)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// rememberAddress notes where a browser opens the web UI, so `fill --wait` can
// print a link that works behind Docker's port mapping or a proxy. Health checks
// don't ask for HTML, so they don't count.
func (s *Server) rememberAddress(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if browser.RemoteConfigured() && r.Method == http.MethodGet && strings.Contains(r.Header.Get("Accept"), "text/html") {
			scheme := "http://"
			if r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https" {
				scheme = "https://"
			}
			if addr := scheme + r.Host; s.webAddress.Swap(addr) != addr {
				browser.SaveWebAddress(s.dataDir, addr)
			}
		}
		next.ServeHTTP(w, r)
	})
}
