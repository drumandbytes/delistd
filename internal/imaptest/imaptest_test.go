// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package imaptest

import (
	"fmt"
	"testing"

	"github.com/emersion/go-imap/client"

	"github.com/drumandbytes/delistd/internal/config"
)

// A client that hangs up right after STARTTLS leaves the server still upgrading
// the connection when the test ends; closing must not race with that (-race).
func TestCloseDuringStartTLS(t *testing.T) {
	for i := range 20 {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			s := StartWith(t, Options{})
			c, err := client.Dial(fmt.Sprintf("127.0.0.1:%d", s.Inbox.Port))
			if err != nil {
				t.Fatal(err)
			}
			if err := c.StartTLS(config.TLSFor(s.Inbox.Server)); err != nil {
				t.Fatal(err)
			}
			_ = c.Terminate()
		})
	}
}
