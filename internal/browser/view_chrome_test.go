// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package browser

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/remote"
)

// remoteChrome starts a headless Chrome with a DevTools port, standing in for
// the compose sidecar.
func remoteChrome(t *testing.T) string {
	t.Helper()
	requireChrome(t).Close()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := strconv.Itoa(ln.Addr().(*net.TCPAddr).Port)
	_ = ln.Close()
	opts := append([]chromedp.ExecAllocatorOption{
		chromedp.NoFirstRun, chromedp.NoDefaultBrowserCheck, chromedp.DisableGPU, chromedp.Headless,
		remote.WebSocket, chromedp.Flag("remote-debugging-port", port),
	}, extraAllocatorOptions...)
	allocCtx, cancelAlloc := chromedp.NewExecAllocator(context.Background(), opts...)
	t.Cleanup(cancelAlloc)
	host, cancelHost := chromedp.NewContext(allocCtx)
	t.Cleanup(cancelHost)
	if err := chromedp.Do(host); err != nil {
		t.Skipf("could not start a Chrome with a debugging port: %v", err)
	}
	return "http://127.0.0.1:" + port
}

// The fake check is a local fixture: a text field at a known place.
const handoffForm = `<body style="margin:0"><form action="/done" method="post">
<input name="email" type="email"><button type="submit">Send</button>
<div id="gate"><p>Enter the security code</p><input name="captcha" id="captcha" style="position:absolute;left:400px;top:200px;width:200px;height:40px"></div>
</form></body>`

// A person solves the check through a second connection while NavigateAndFill
// waits, and the fill then submits the form.
func TestHandoffLetsAPersonFinishARemoteForm(t *testing.T) {
	remoteURL := remoteChrome(t)
	var got atomic.Value
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			_ = r.ParseForm()
			got.Store(r.Form.Get("captcha") + "|" + r.Form.Get("email"))
			_, _ = fmt.Fprint(w, "thanks")
			return
		}
		w.Header().Set("Content-Type", "text/html")
		_, _ = fmt.Fprint(w, handoffForm)
	}))
	defer srv.Close()
	plainHTTPOK = true
	defer func() { plainHTTPOK = false }()

	dir := HandoffDir(t.TempDir())
	cfg := DefaultConfig()
	cfg.RemoteURL, cfg.HandoffDir, cfg.WaitForUser = remoteURL, dir, true
	asked := 0
	cfg.WaitCallback = func() error {
		asked++
		waiting := Handoffs(dir)
		if len(waiting) != 1 || waiting[0].Host != "127.0.0.1" {
			return fmt.Errorf("waiting pages = %+v", waiting)
		}
		v, err := OpenView(remoteURL, waiting[0].ID)
		if err != nil {
			return err
		}
		defer v.Close()
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		img, seq, err := v.Frame(ctx, 0, false)
		if err != nil || len(img) < 100 || img[0] != 0xff {
			return fmt.Errorf("first frame: %d bytes, %v", len(img), err)
		}
		if asked > 1 {
			return nil // the gate and the form ask separately; the code is already in
		}
		x, y := 500/v.width, 220/v.height
		inputs := []ViewInput{{Type: "move", X: x, Y: y}, {Type: "down", X: x, Y: y}, {Type: "up", X: x, Y: y},
			{Type: "key", Key: "a"}, {Type: "key", Key: "x"}, {Type: "key", Key: "Backspace"}, {Type: "text", Text: "bc"}}
		for _, in := range inputs {
			if err := v.Send(in); err != nil {
				return fmt.Errorf("%s: %w", in.Type, err)
			}
		}
		if _, next, err := v.Frame(ctx, seq, false); err != nil || next <= seq {
			return fmt.Errorf("no new frame after typing: %d, %v", next, err)
		}
		return nil
	}
	b, err := New(cfg, testProfile(), []string{"127.0.0.1"})
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	res, err := b.NavigateAndFill(srv.URL, "acme", true)
	if err != nil || !res.SubmitAttempted {
		t.Fatalf("result = %+v, %v", res, err)
	}
	if want := "abc|" + testProfile().Email; got.Load() != want {
		t.Errorf("submitted %v, want %q", got.Load(), want)
	}
	if left := Handoffs(dir); len(left) != 0 {
		t.Errorf("still offered after the wait: %+v", left)
	}
}

func TestHandoffsIgnoreForeignAndStaleFiles(t *testing.T) {
	dir := t.TempDir()
	write := func(name string, since time.Time) {
		raw := fmt.Sprintf(`{"host":"acme.example","since":%q}`, since.Format(time.RFC3339))
		if err := os.WriteFile(dir+"/"+name, []byte(raw), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("0123456789ABCDEF0123456789ABCDEF.json", time.Now())
	write("FFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFF.json", time.Now().Add(-3*time.Hour))
	write("notes.json", time.Now())
	if got := Handoffs(dir); len(got) != 1 || got[0].ID != "0123456789ABCDEF0123456789ABCDEF" {
		t.Errorf("Handoffs = %+v", got)
	}
	if _, ok := FindHandoff(dir+"/sub", "../0123456789ABCDEF0123456789ABCDEF"); ok {
		t.Error("an ID with a path was accepted")
	}
}

// The MCP session offers a blocked page while it is blocked, and tells the
// agent where the user finds it.
func TestAutomationHandoffFollowsTheBlocker(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = fmt.Fprint(w, `<body><div id="gate"><p>Enter the security code</p><input name="captcha"></div><button id="human" onclick="document.getElementById('gate').remove()">Done</button></body>`)
	}))
	defer srv.Close()
	cfg := DefaultConfig()
	cfg.RemoteURL, cfg.HandoffDir = remoteChrome(t), HandoffDir(t.TempDir())
	s, err := NewAutomationSession(cfg, testProfile(), URLPolicy{LocalOrigin: srv.URL})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	snap, err := s.Open(context.Background(), srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(snap.Blocker, "/handoff") || len(Handoffs(cfg.HandoffDir)) != 1 {
		t.Fatalf("blocker = %q, waiting = %v", snap.Blocker, Handoffs(cfg.HandoffDir))
	}
	if err := chromedp.Do(s.b.ctx, chromedp.Click("#human")); err != nil {
		t.Fatal(err)
	}
	if snap, err = s.Observe(context.Background()); err != nil || snap.Blocker != "" {
		t.Fatalf("after the check: %+v, %v", snap, err)
	}
	if left := Handoffs(cfg.HandoffDir); len(left) != 0 {
		t.Errorf("still offered: %v", left)
	}
}

// openPage opens html in the remote Chrome the way a waiting fill does.
func openPage(t *testing.T, remoteURL, html string) (*Browser, string) {
	t.Helper()
	cfg := DefaultConfig()
	cfg.RemoteURL = remoteURL
	b, err := New(cfg, testProfile(), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(b.Close)
	if err := b.start(); err != nil {
		t.Fatal(err)
	}
	if err := chromedp.Do(b.ctx, chromedp.Navigate("data:text/html,"+html)); err != nil {
		t.Fatal(err)
	}
	return b, string(chromedp.FromContext(b.ctx).Target.TargetID)
}

func TestViewLeavesNothingBehind(t *testing.T) {
	remoteURL := remoteChrome(t)
	b, id := openPage(t, remoteURL, "<body>still here")
	watch := func() {
		v, err := OpenView(remoteURL, id)
		if err != nil {
			t.Fatal(err)
		}
		if img, _, err := v.Frame(context.Background(), 0, false); err != nil || img == nil {
			t.Fatalf("no frame: %v", err)
		}
		v.Close()
	}
	settled := func(limit int) int {
		n := runtime.NumGoroutine()
		for i := 0; i < 50 && n > limit; i++ {
			time.Sleep(100 * time.Millisecond)
			n = runtime.NumGoroutine()
		}
		return n
	}
	before := runtime.NumGoroutine()
	for range 15 {
		watch()
	}
	if after := settled(before); after > before+3 {
		t.Errorf("goroutines grew from %d to %d over 15 views", before, after)
	}
	if body, err := chromedp.Run(b.ctx, chromedp.Evaluate[string]("document.body.innerText")); err != nil || body != "still here" {
		t.Errorf("the page after watching = %q, %v", body, err)
	}
	v, err := OpenView(remoteURL, id)
	if err != nil {
		t.Fatal(err)
	}
	defer v.Close()
	_, seq, err := v.Frame(context.Background(), 0, false)
	if err != nil {
		t.Fatal(err)
	}
	b.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, _, err := v.Frame(ctx, seq, false); err == nil {
		t.Error("a watcher isn't told that the page closed")
	}
	if img, _, err := v.Frame(ctx, 0, false); err == nil {
		t.Errorf("a closed page still shows its last picture (%d bytes)", len(img))
	}
	if _, err := OpenView(remoteURL, id); !errors.Is(err, ErrPageGone) {
		t.Errorf("a closed page: %v, want ErrPageGone", err)
	}
}

// A process killed at a CAPTCHA must not leave its tab in the sidecar.
func TestKilledProcessLeavesNoTab(t *testing.T) {
	if remoteURL := os.Getenv("DELISTD_TEST_ABANDON"); remoteURL != "" {
		_, id := openPage(t, remoteURL, "<body>personal data")
		fmt.Println("TAB", id)
		select {} // killed by the parent
	}
	remoteURL := remoteChrome(t)
	cmd := exec.Command(os.Args[0], "-test.run", "^TestKilledProcessLeavesNoTab$") //nolint:gosec // this test binary
	cmd.Env = append(os.Environ(), "DELISTD_TEST_ABANDON="+remoteURL)
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	var id string
	for lines := bufio.NewScanner(out); id == "" && lines.Scan(); {
		id, _ = strings.CutPrefix(lines.Text(), "TAB ")
		if !targetIDRE.MatchString(id) {
			id = ""
		}
	}
	_ = cmd.Process.Kill()
	_ = cmd.Wait()
	if id == "" {
		t.Fatal("the child opened no tab")
	}
	for range 50 {
		v, err := OpenView(remoteURL, id)
		if errors.Is(err, ErrPageGone) {
			return
		}
		if err == nil {
			v.Close()
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Error("the killed process's tab is still open")
}

func TestViewPassesAFileToTheForm(t *testing.T) {
	remoteURL := remoteChrome(t)
	b, id := openPage(t, remoteURL, `<body style="margin:0"><input type="file" id="f" style="position:absolute;left:0;top:0;width:400px;height:60px" onchange="this.files[0].text().then(t=>document.title=this.files[0].name+'|'+this.files[0].type+'|'+t)">`)
	v, err := OpenView(remoteURL, id)
	if err != nil {
		t.Fatal(err)
	}
	defer v.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_, seq, err := v.Frame(ctx, 0, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := v.GiveFile("early.txt", "text/plain", []byte("x")); err == nil {
		t.Error("a file was accepted before the page asked for one")
	}
	x, y := 40/v.width, 15/v.height
	for _, typ := range []string{"move", "down", "up"} {
		if err := v.Send(ViewInput{Type: typ, X: x, Y: y}); err != nil {
			t.Fatal(err)
		}
	}
	for !v.WantsFile() {
		if ctx.Err() != nil {
			t.Fatal("the file field did not ask")
		}
		_, seq, _ = v.Frame(ctx, seq, false)
	}
	if err := v.GiveFile("määrus.txt", "text/plain", []byte("hello \"there\"\n")); err != nil {
		t.Fatal(err)
	}
	if v.WantsFile() {
		t.Error("still asking after the file arrived")
	}
	title := ""
	for title == "" && ctx.Err() == nil {
		title, _ = chromedp.Run(b.ctx, chromedp.Title())
	}
	if want := `määrus.txt|text/plain|hello "there"`; title != want {
		t.Errorf("the page got %q, want %q", title, want)
	}
}

func TestWebAddress(t *testing.T) {
	dir := t.TempDir()
	for _, c := range []struct{ save, want string }{
		{"", "http://localhost:8080"},
		{"http://localhost:18080", "http://localhost:18080"},
		{"https://delistd.example.com", "https://delistd.example.com"},
		{"http://evil\x1b[2J", "https://delistd.example.com"}, // not a plain origin: ignored
		{"http://a/b", "https://delistd.example.com"},
	} {
		SaveWebAddress(dir, c.save)
		if got := WebAddress(dir); got != c.want {
			t.Errorf("after %q: %q, want %q", c.save, got, c.want)
		}
	}
}
