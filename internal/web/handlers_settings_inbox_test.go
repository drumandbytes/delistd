// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"net/http"
	"net/url"
	"path/filepath"
	"testing"

	"github.com/drumandbytes/delistd/internal/config"
)

// Saving the mail account must not forget the inbox settings that other
// forms (or config.yaml) own.
func TestHandleSettingsInboxKeepsAccountRepliesAndAuthServerID(t *testing.T) {
	cfg := testConfig()
	cfg.Inbox.AccountReplies = config.AccountRepliesLabel
	cfg.Inbox.AuthServerID = "mx.example.org"
	s := newTestServer(t, cfg)
	s.configPath = filepath.Join(t.TempDir(), "config.yaml")
	form := url.Values{"mail_provider": {"gmail"}, "mail_address": {"user@example.org"}, "mail_password": {"pw"}}
	if w := postInbox(t, s, form); w.Code != http.StatusOK {
		t.Fatalf("got %d: %s", w.Code, w.Body.String())
	}
	in := s.getConfig().Inbox
	if in.AccountReplies != config.AccountRepliesLabel || in.AuthServerID != "mx.example.org" {
		t.Errorf("saving the inbox form dropped account_replies/auth_server_id: %+v", in)
	}
}
