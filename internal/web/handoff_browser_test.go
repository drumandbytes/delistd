// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/remote"
	"github.com/drumandbytes/delistd/internal/browser"
	"github.com/drumandbytes/delistd/internal/testenv"
)

// The whole way through the web UI's endpoints against a real page: see it,
// press its file field, hand over a file, and get 410 once the page is gone.
func TestHandoffEndpointsInRealBrowser(t *testing.T) {
	startChrome(t) // skips without Chrome
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := strconv.Itoa(ln.Addr().(*net.TCPAddr).Port)
	_ = ln.Close()
	alloc, cancelAlloc := chromedp.NewExecAllocator(context.Background(), append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.ExecPath(testenv.ChromePath()), chromedp.NoSandbox, remote.WebSocket, chromedp.Flag("remote-debugging-port", port))...)
	defer cancelAlloc()
	host, cancelHost := chromedp.NewContext(alloc)
	defer cancelHost()
	if err := chromedp.Do(host); err != nil {
		t.Fatal(err)
	}
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = io.WriteString(w, `<input type="file" style="position:fixed;inset:0;width:100vw;height:100vh" onchange="this.files[0].text().then(t=>document.title=this.files[0].name+'|'+t)">`)
	}))
	defer site.Close()
	page, closePage := chromedp.NewContext(host)
	defer closePage()
	if err := chromedp.Do(page, chromedp.Navigate(site.URL)); err != nil {
		t.Fatal(err)
	}
	id := string(chromedp.FromContext(page).Target.TargetID)

	s := smokeServer(t)
	s.dataDir = t.TempDir()
	defer s.views.closeAll()
	t.Setenv("DELISTD_CHROME_URL", "http://127.0.0.1:"+port)
	dir := browser.HandoffDir(s.dataDir)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	note := filepath.Join(dir, id+".json")
	if err := os.WriteFile(note, []byte(`{"host":"acme.example","since":"`+time.Now().Format(time.RFC3339)+`"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	router := s.setupRouter()
	do := func(method, action, body string, want int) *httptest.ResponseRecorder {
		t.Helper()
		r := loopbackRequest(method, "/handoff/"+id+"/"+action, strings.NewReader(body))
		r.Header.Set("X-Handoff", "1")
		r.Header.Set("Content-Type", "text/plain")
		r.Header.Set("X-File-Name", "m%C3%A4%C3%A4rus.txt")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, r)
		if rec.Code != want {
			t.Fatalf("%s %s = %d (%s), want %d", method, action, rec.Code, rec.Body, want)
		}
		return rec
	}

	frame := do(http.MethodGet, "frame", "", http.StatusOK)
	if frame.Header().Get("Content-Type") != "image/jpeg" || frame.Header().Get("X-Frame") == "" || frame.Body.Len() == 0 {
		t.Errorf("first frame: %v, %d bytes", frame.Header(), frame.Body.Len())
	}
	do(http.MethodPost, "input", "not json", http.StatusBadRequest)
	do(http.MethodPost, "input", `{"type":"nonsense"}`, http.StatusBadGateway)
	do(http.MethodPost, "file", "too early", http.StatusBadGateway)
	do(http.MethodPost, "file", strings.Repeat("x", browser.MaxUpload+1), http.StatusRequestEntityTooLarge)
	for _, typ := range []string{"move", "down", "up"} {
		do(http.MethodPost, "input", `{"type":"`+typ+`","x":0.5,"y":0.5}`, http.StatusNoContent)
	}
	// a still page answers when the file field asks, not after the full wait
	last := frame.Header().Get("X-Frame")
	for deadline := time.Now().Add(20 * time.Second); ; {
		r := loopbackRequest(http.MethodGet, "/handoff/"+id+"/frame?after="+last, nil)
		r.Header.Set("X-Handoff", "1")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, r)
		if rec.Header().Get("X-Wants-File") == "1" {
			break
		}
		if n := rec.Header().Get("X-Frame"); n != "" {
			last = n
		}
		if time.Now().After(deadline) {
			t.Fatal("the page never said it wants a file")
		}
	}
	do(http.MethodPost, "file", "hello", http.StatusNoContent)
	if _, err := chromedp.Run(page, chromedp.PollFunction[bool](`() => document.title === 'määrus.txt|hello'`, chromedp.WithPollingTimeout(10*time.Second))); err != nil {
		t.Errorf("the file did not arrive: %v", err)
	}

	closePage()
	// The server hears that the tab closed on its own connection to Chrome, which
	// can be a moment later. Until then it may still serve the last picture.
	for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(50 * time.Millisecond) {
		r := loopbackRequest(http.MethodGet, "/handoff/"+id+"/frame", nil)
		r.Header.Set("X-Handoff", "1")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, r)
		if rec.Code == http.StatusGone {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("frame of a closed page = %d, want %d", rec.Code, http.StatusGone)
		}
	}
	if _, err := os.Stat(note); !os.IsNotExist(err) {
		t.Error("a closed page is still offered")
	}
}
