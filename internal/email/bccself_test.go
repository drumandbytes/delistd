// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package email

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/smtptest"
)

func TestCopyToSelf(t *testing.T) {
	const from, me, broker = "Jane Doe <jane@example.org>", "jane@example.org", "privacy@acme.example"
	for _, tc := range []struct {
		name    string
		on      bool
		to      string
		reject  string
		want    []string
		success bool
	}{
		{"off", false, broker, "", []string{broker}, true},
		{"on", true, broker, "", []string{broker, me}, true},
		{"copy refused", true, broker, me, []string{broker}, true},
		{"copy hangs up", true, broker, "", []string{broker, broker}, true},
		{"broker refused", true, broker, broker, nil, false},
		{"already to self", true, "Jane@example.org", "", []string{"Jane@example.org"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			relay := smtptest.Start(t)
			if tc.name == "copy hangs up" {
				relay.HangUpOn(me)
			}
			if tc.reject != "" {
				relay.Reject(tc.reject, true)
			}
			cfg := &config.Config{Options: config.Options{BCCSelf: tc.on}}
			res := SenderFor(cfg, relay.Email(from)).Send(context.Background(), Message{To: tc.to, From: from, Subject: "s", Body: "b"})
			if res.Success != tc.success {
				t.Errorf("success = %v, error %v", res.Success, res.Error)
			}
			if got := relay.Recipients(); !slices.Equal(got, tc.want) {
				t.Errorf("recipients = %q, want %q", got, tc.want)
			}
			data := strings.Join(relay.Data(), "")
			if want := map[bool]int{true: 1}[tc.success]; len(relay.Data()) != want {
				t.Errorf("%d letters sent, want %d", len(relay.Data()), want)
			}
			if strings.Contains(strings.ToLower(data), "bcc") {
				t.Errorf("the letter names the copy:\n%s", data)
			}
		})
	}
}

// Only connection tests may skip SenderFor: any other letter would miss its copy.
func TestRealSendsUseSenderFor(t *testing.T) {
	allowed := []string{"cmd/delistd/cmd_test_email.go", "internal/web/handlers_setup.go", "internal/web/oauth.go", "internal/email/smtp.go"}
	repo := os.DirFS(filepath.Join("..", ".."))
	for _, dir := range []string{"cmd", "internal"} {
		err := fs.WalkDir(repo, dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return err
			}
			src, err := fs.ReadFile(repo, path)
			if err != nil {
				return err
			}
			if strings.Contains(string(src), "NewSMTPSender(") && !slices.Contains(allowed, path) {
				t.Errorf("%s uses NewSMTPSender: a real letter must use SenderFor, or options.bcc_self misses it", path)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}
