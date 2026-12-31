// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/dataset"
	"github.com/spf13/cobra"
)

func updateCmd() *cobra.Command {
	var (
		url   string
		check bool
		force bool
	)

	cmd := &cobra.Command{
		Use:        "update",
		SuggestFor: []string{"update-brokers"}, // names until 4.0
		Short:      "Fetch the latest signed broker list, account checklist and authorities",
		Long: `Download the newest release of the lists: brokers, the account checklist and
the data protection authorities. It replaces the copies built into this binary
until the next app upgrade. Delistd checks the release's signature against the
keys built into this binary and refuses anything else.

--url takes the folder of another signed release (ending in /), or one
brokers.yaml of your choice. The YAML file is not signed, so only use a source
you trust.

The app itself is not updated. Never runs automatically.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runUpdateBrokers(url, check, force)
		},
	}

	cmd.Flags().StringVar(&url, "url", broker.DefaultUpdateURL, "release folder (ending in /), or the URL of an unsigned brokers.yaml")
	cmd.Flags().BoolVar(&check, "check", false, "only report whether an update is available (exit 1 if so); write nothing")
	cmd.Flags().BoolVar(&force, "force", false, "apply the list even when more than 20% of the entries changed their email, links or id")

	return cmd
}

// errUpdateAvailable is --check's "update available" result: exit 1.
var errUpdateAvailable = errors.New("broker list update available")

func runUpdateBrokers(url string, check, force bool) error {
	res, err := broker.Update(context.Background(), url, check, force)
	if err != nil {
		return err
	}
	if !res.Changed {
		fmt.Printf("✓ Broker list is up to date (%d entries).\n", res.Before)
		return nil
	}
	if check {
		fmt.Println("⬆️  A newer broker list is available. Run `delistd update` to fetch it.")
		return errUpdateAvailable // main exits 1 (stability.md)
	}
	fmt.Println("⬇️  Broker list updated")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	if !res.Issued.IsZero() {
		fmt.Printf("   Signed release of %s\n", res.Issued.Format(time.DateOnly))
	} else if strings.HasSuffix(url, "/") {
		fmt.Println("   Back to the published list")
	} else {
		fmt.Println("   ⚠️  This source is not signed")
	}
	fmt.Printf("   %d entries (was %d), %d changed their address or links\n", res.Count, res.Before, res.EmailsChanged)
	if res.Own > 0 {
		fmt.Printf("   + %d of your own, kept (%s)\n", res.Own, broker.LocalPath())
	}
	printChanges(res.Changes)
	return nil
}

const maxChangesShown = 40

// printChanges lists the addresses and links that moved: where requests and the
// browser go from now on.
func printChanges(all []dataset.Change) {
	routes := slices.DeleteFunc(slices.Clone(all), func(c dataset.Change) bool { return !c.Route })
	if len(routes) == 0 {
		return
	}
	fmt.Printf("\nChanged addresses and links (%d):\n", len(routes))
	for _, c := range routes[:min(len(routes), maxChangesShown)] {
		fmt.Println("   " + c.String())
	}
	if n := len(routes) - maxChangesShown; n > 0 {
		fmt.Printf("   and %d more\n", n)
	}
}
