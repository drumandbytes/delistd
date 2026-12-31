// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package browser

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/dom"
	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/cdproto/target"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
	"github.com/chromedp/chromedp/remote"
)

const (
	viewStartWait = 15 * time.Second
	viewInputWait = 5 * time.Second
)

// View shows a page another process opened and passes a person's input to it.
// Closing it leaves the page open.
type View struct {
	ctx   context.Context
	close func()
	gone  <-chan struct{} // closed when the page closes; ctx doesn't end by itself then

	mu            sync.Mutex
	jpeg          []byte
	seq           int64             // number of the frame in jpeg
	ack           int64             // that frame's DevTools session number, 0 once acknowledged
	changed       chan struct{}     // closed and replaced on every frame
	width, height float64           // the page's viewport in CSS pixels
	fileInput     cdp.BackendNodeID // the file field the person clicked, 0 when none waits
}

// ErrPageGone means the page was closed, so it can't be waiting for anyone.
var ErrPageGone = errors.New("the page was closed")

// MaxUpload bounds a file for a form: it is held in memory on its way through.
const MaxUpload = 10 << 20

// OpenView attaches to the page and starts its screencast. Chrome sends a frame
// only when the page changed and the previous one was acknowledged, so an idle
// page costs nothing and a slow viewer isn't flooded.
func OpenView(remoteURL, id string) (*View, error) {
	allocCtx, cancelAlloc := remote.NewAllocator(context.Background(), remoteURL)
	v := &View{changed: make(chan struct{})}
	ctx, cancel := chromedp.NewContext(allocCtx,
		chromedp.WithTargetID(target.ID(id)), chromedp.WithDetachOnCancel(), chromedp.WithListener(v.onEvent))
	v.ctx = ctx
	v.close = sync.OnceFunc(func() { cancel(); cancelAlloc() })

	quality := int64(70)
	done := make(chan error, 1)
	go func() {
		// on ctx itself: the first action's context owns the connection
		infos, err := chromedp.Targets(ctx)
		if err != nil {
			done <- err
			return
		}
		if !slices.ContainsFunc(infos, func(t *target.Info) bool { return string(t.TargetID) == id }) {
			done <- ErrPageGone
			return
		}
		// a file field opens no dialog without a window; ask the person instead
		if _, err := chromedp.Call(ctx, page.SetInterceptFileChooserDialog, page.SetInterceptFileChooserDialogParams{Enabled: true}); err != nil {
			done <- err
			return
		}
		_, err = chromedp.Call(ctx, page.StartScreencast, page.StartScreencastParams{
			Format: page.StartScreencastFormatJpeg, Quality: &quality, MaxWidth: 1920, MaxHeight: 1080,
		})
		done <- err
	}()
	select {
	case err := <-done:
		if err != nil {
			v.close()
			return nil, fmt.Errorf("show the page: %w", err)
		}
	case <-time.After(viewStartWait):
		v.close()
		return nil, errors.New("show the page: the browser did not answer in time")
	}
	gone, err := chromedp.Detached(ctx)
	if err != nil {
		v.close()
		return nil, fmt.Errorf("show the page: %w", err)
	}
	v.gone = gone
	return v, nil
}

// Close detaches from the page, which also ends the screencast.
func (v *View) Close() { v.close() }

func (v *View) onEvent(ev any) {
	if e, ok := ev.(*page.EventFileChooserOpened); ok && e.BackendNodeID != 0 {
		v.mu.Lock()
		defer v.mu.Unlock()
		v.fileInput = e.BackendNodeID
		v.wake()
		return
	}
	e, ok := ev.(*page.EventScreencastFrame)
	if !ok {
		return
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	v.jpeg, v.ack = e.Data, e.SessionID
	v.seq++
	if e.Metadata != nil {
		v.width, v.height = e.Metadata.DeviceWidth, e.Metadata.DeviceHeight
	}
	v.wake()
}

// wake lets every waiting Frame call look again; v.mu is held.
func (v *View) wake() {
	close(v.changed)
	v.changed = make(chan struct{})
}

// WantsFile reports whether the person clicked a file field and it still waits.
func (v *View) WantsFile() bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.fileInput != 0
}

// setFileJS builds the file inside the page: Chrome may run in another container,
// where DOM.setFileInputFiles would look for the path.
const setFileJS = `function(name, type, data) {
	const bytes = Uint8Array.from(atob(data), (c) => c.charCodeAt(0));
	const list = new DataTransfer();
	list.items.add(new File([bytes], name, { type }));
	this.files = list.files;
	this.dispatchEvent(new Event('input', { bubbles: true }));
	this.dispatchEvent(new Event('change', { bubbles: true }));
}`

// GiveFile puts a file into the field the person clicked.
func (v *View) GiveFile(name, mime string, data []byte) error {
	if len(data) > MaxUpload {
		return errors.New("the file is too large")
	}
	v.mu.Lock()
	node := v.fileInput
	v.mu.Unlock()
	if node == 0 {
		return errors.New("no file field is waiting")
	}
	ctx, cancel := context.WithTimeout(v.ctx, viewStartWait)
	defer cancel()
	field, err := chromedp.Call(ctx, dom.ResolveNode, dom.ResolveNodeParams{BackendNodeID: node, ObjectGroup: "handoff"})
	if err != nil {
		return err
	}
	// else the page keeps the node, and through it the file, alive
	defer func() {
		_, _ = chromedp.Call(ctx, runtime.ReleaseObjectGroup, runtime.ReleaseObjectGroupParams{ObjectGroup: "handoff"})
	}()
	args := make([]*runtime.CallArgument, 0, 3)
	for _, s := range []string{name, mime, base64.StdEncoding.EncodeToString(data)} {
		raw, err := json.Marshal(s)
		if err != nil {
			return err
		}
		args = append(args, &runtime.CallArgument{Value: raw})
	}
	res, err := chromedp.Call(ctx, runtime.CallFunctionOn, runtime.CallFunctionOnParams{FunctionDeclaration: setFileJS, ObjectID: field.Object.ObjectID, Arguments: args})
	if err != nil {
		return err
	}
	if res.ExceptionDetails != nil {
		return errors.New("the page did not take the file")
	}
	v.mu.Lock()
	if v.fileInput == node {
		v.fileInput = 0
	}
	v.mu.Unlock()
	return nil
}

// Frame returns the newest frame once it is newer than after. The image is nil
// when there is none by the time ctx ends, or as soon as the page asks for a
// file the viewer doesn't know about (sawFile).
func (v *View) Frame(ctx context.Context, after int64, sawFile bool) ([]byte, int64, error) {
	for {
		select {
		case <-v.gone: // its last picture is no use
			return nil, 0, ErrPageGone
		default:
		}
		v.mu.Lock()
		img, seq, ack, changed := v.jpeg, v.seq, v.ack, v.changed
		if seq > after {
			v.mu.Unlock()
			return img, seq, nil
		}
		if v.fileInput != 0 && !sawFile {
			v.mu.Unlock()
			return nil, seq, nil
		}
		v.ack = 0
		v.mu.Unlock()

		if ack != 0 { // the viewer has this one: ask Chrome for the next
			if _, err := chromedp.Call(v.ctx, page.ScreencastFrameAck, page.ScreencastFrameAckParams{SessionID: ack}); err != nil {
				return nil, 0, err
			}
		}
		select {
		case <-changed:
		case <-v.gone:
			return nil, 0, ErrPageGone
		case <-ctx.Done():
			return nil, seq, nil
		case <-v.ctx.Done():
			return nil, 0, v.ctx.Err()
		}
	}
}

// ViewInput is one thing the person did. X and Y are fractions of the picture,
// so the viewer doesn't need to know the page's size.
type ViewInput struct {
	Type    string  `json:"type"` // move, down, up, wheel, key, text
	X       float64 `json:"x"`
	Y       float64 `json:"y"`
	DeltaX  float64 `json:"dx"`
	DeltaY  float64 `json:"dy"`
	Pressed bool    `json:"pressed"` // move: the left button is held
	Key     string  `json:"key"`     // a KeyboardEvent.key
	Text    string  `json:"text"`    // pasted text
}

var viewKeys = map[string]string{
	"Backspace": kb.Backspace, "Tab": kb.Tab, "Enter": kb.Enter, "Delete": kb.Delete,
	"ArrowLeft": kb.ArrowLeft, "ArrowRight": kb.ArrowRight, "ArrowUp": kb.ArrowUp, "ArrowDown": kb.ArrowDown,
	"Home": kb.Home, "End": kb.End, "PageUp": kb.PageUp, "PageDown": kb.PageDown,
}

// Send passes one input to the page.
func (v *View) Send(in ViewInput) error {
	ctx, cancel := context.WithTimeout(v.ctx, viewInputWait)
	defer cancel()
	v.mu.Lock()
	w, h := v.width, v.height
	v.mu.Unlock()

	switch in.Type {
	case "move", "down", "up", "wheel":
		if in.X < 0 || in.X > 1 || in.Y < 0 || in.Y > 1 {
			return errors.New("position is outside the page")
		}
		return chromedp.Do(ctx, chromedp.Func(func(ctx context.Context, t *chromedp.Target) error {
			_, err := cdp.Call(ctx, t, input.DispatchMouseEvent, mouseEvent(in, w, h))
			return err
		}))
	case "text":
		if len(in.Text) > 4000 {
			return errors.New("text is too long")
		}
		_, err := chromedp.Call(ctx, input.InsertText, input.InsertTextParams{Text: in.Text})
		return err
	case "key":
		key := in.Key
		if named, ok := viewKeys[key]; ok {
			key = named
		} else if len([]rune(key)) != 1 {
			return errors.New("key is not supported")
		}
		for _, ev := range kb.Encode([]rune(key)[0]) {
			if _, err := chromedp.Call(ctx, input.DispatchKeyEvent, *ev); err != nil {
				return err
			}
		}
		return nil
	}
	return errors.New("unknown input type")
}

func mouseEvent(in ViewInput, w, h float64) input.DispatchMouseEventParams {
	p := input.DispatchMouseEventParams{X: in.X * w, Y: in.Y * h}
	switch in.Type {
	case "down":
		p.Type, p.Button, p.Buttons, p.ClickCount = input.DispatchMouseEventTypeMousePressed, input.MouseButtonLeft, 1, 1
	case "up":
		p.Type, p.Button, p.ClickCount = input.DispatchMouseEventTypeMouseReleased, input.MouseButtonLeft, 1
	case "wheel":
		p.Type, p.DeltaX, p.DeltaY = input.DispatchMouseEventTypeMouseWheel, in.DeltaX, in.DeltaY
	default:
		p.Type = input.DispatchMouseEventTypeMouseMoved
		if in.Pressed {
			p.Button, p.Buttons = input.MouseButtonLeft, 1
		}
	}
	return p
}
