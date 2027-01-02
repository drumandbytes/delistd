// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package email

import (
	"strings"
	"testing"
	"time"
)

func TestFormatMessageThreadsOnlyWellFormedIDs(t *testing.T) {
	m := formatMessage(Message{To: "a@b.c", From: "d@e.f", References: []string{"<req@x>", "bad\r\nBcc: z@z", "<reply@y>"}}, "<new@x>", time.Unix(0, 0))
	if !strings.Contains(m, "In-Reply-To: <reply@y>\r\n") || !strings.Contains(m, "References: <req@x>\r\n <reply@y>\r\n") || strings.Contains(m, "Bcc") {
		t.Errorf("headers:\n%s", m)
	}
}
