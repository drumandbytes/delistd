// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package history

import "strings"

// Why nobody vouched for a reply's sender, as stored in BrokerResponse.HeldReason.
const (
	HeldNoResults     = "no_results"
	HeldUnknownServer = "unknown_server:" // followed by the server's name when it is a plain hostname
	HeldICloudOrder   = "icloud_order"
	HeldNotPassed     = "not_passed"
)

// HeldText is the sentence for a HeldReason, "" for an empty or unknown one.
// The web UI translates it, so goFragments must cover every case.
func HeldText(reason string) string {
	if name, ok := strings.CutPrefix(reason, HeldUnknownServer); ok {
		if name == "" {
			return "The check results do not name a server Delistd knows, so the sender may have written them."
		}
		return "The check results come from " + name + ", which Delistd does not know. If that is your own mail server, add its name in the inbox settings. If it is not, the sender may have written them."
	}
	switch reason {
	case HeldNoResults:
		return "Your mail server added no check results to this email, so nothing confirms who sent it."
	case HeldICloudOrder:
		return "iCloud's check results are incomplete or in an order Delistd does not expect."
	case HeldNotPassed:
		return "Your mail server checked the sender, and neither DMARC nor DKIM passed for the sender's domain."
	}
	return ""
}
