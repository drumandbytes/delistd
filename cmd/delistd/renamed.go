// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import "github.com/spf13/cobra"

// renamedCommands are the pre-3.9 names. They work unchanged through 3.x, stay
// out of --help and print a one-line note on stderr. 4.0 removes them.
var renamedCommands = []struct {
	name, now string
	build     func() *cobra.Command
}{
	{"update-brokers", "delistd update", updateCmd},
	{"list-brokers", "delistd brokers list", brokersListCmd},
	{"add-broker", "delistd brokers add", brokersAddCmd},
	{"mark-bounced", "delistd bounces mark", bouncesMarkCmd},
	{"cleanup-bounces", "delistd bounces clear", bouncesClearCmd},
	{"status", "delistd pipeline` or `delistd pipeline requests", statusCmd},
}

func addRenamedCommands(root *cobra.Command) {
	for _, r := range renamedCommands {
		cmd := r.build()
		cmd.Use = r.name + cmd.Use[len(cmd.Name()):] // keep the argument hint
		cmd.Deprecated = "and Delistd 4.0 removes it. Use `" + r.now + "`."
		root.AddCommand(cmd)
	}
}
