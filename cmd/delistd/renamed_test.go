// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"bytes"
	"strings"
	"testing"
)

// 4.0 dropped the pre-3.9 names; the error for one names the group to use.
func TestOldCommandNamesPointToTheNewOnes(t *testing.T) {
	for old, now := range map[string]string{
		"update-brokers":  "update",
		"list-brokers":    "brokers",
		"add-broker":      "brokers",
		"mark-bounced":    "bounces",
		"cleanup-bounces": "bounces",
		"status":          "pipeline",
	} {
		e := newCLIEnv(t, "")
		_, err := e.run(t, "", old)
		if err == nil || !strings.Contains(err.Error(), "unknown command") || !strings.Contains(err.Error(), "\t"+now+"\n") {
			t.Errorf("%s: err = %v, want a suggestion of %q", old, err, now)
		}
	}
}

func TestHelpLeavesOutMaintainerCommands(t *testing.T) {
	var help bytes.Buffer
	root := newRootCmd()
	root.SetOut(&help)
	root.SetArgs([]string{"--help"})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	for _, hidden := range []string{"audit-brokers", "validate-brokers"} {
		if strings.Contains(help.String(), hidden) {
			t.Errorf("--help lists %q", hidden)
		}
	}
}
