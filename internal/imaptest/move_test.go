// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package imaptest

import (
	"strings"
	"testing"
	"time"

	"github.com/emersion/go-imap"
)

// MOVE takes only the named UIDs; another \Deleted message stays put.
func TestMoveMessagesLeavesOtherDeletedMail(t *testing.T) {
	s := StartWith(t, Options{Move: true})
	inbox := s.Mailbox(t, "INBOX")
	s.Mailbox(t, "Dest")
	for range 2 {
		if err := inbox.CreateMessage(nil, time.Now(), strings.NewReader("Subject: x\r\n\r\nb")); err != nil {
			t.Fatal(err)
		}
	}
	before := len(inbox.Messages)
	deletedUID, moveUID := inbox.Messages[before-2].Uid, inbox.Messages[before-1].Uid
	one := func(u uint32) *imap.SeqSet { var q imap.SeqSet; q.AddNum(u); return &q }
	if err := inbox.UpdateMessagesFlags(true, one(deletedUID), imap.AddFlags, []string{imap.DeletedFlag}); err != nil {
		t.Fatal(err)
	}
	if err := (moveMailbox{inbox}).MoveMessages(true, one(moveUID), "Dest"); err != nil {
		t.Fatal(err)
	}
	var uids []uint32
	for _, m := range inbox.Messages {
		uids = append(uids, m.Uid)
	}
	if len(uids) != before-1 || uids[len(uids)-1] != deletedUID {
		t.Errorf("inbox UIDs %v: want the moved %d gone and %d kept", uids, moveUID, deletedUID)
	}
	if s.Count(t, "Dest") != 1 {
		t.Errorf("Dest has %d messages, want 1", s.Count(t, "Dest"))
	}
}
