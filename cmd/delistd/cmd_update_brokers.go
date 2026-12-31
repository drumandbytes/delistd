// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/drumandbytes/delistd/internal/broker"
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
		Short:      "Fetch the latest broker list from the public repository",
		Long: `Download a fresh data/brokers.yaml from the public repo into
~/.delistd/brokers.yaml, which then takes precedence over the copy built into
this binary. The request is conditional (If-None-Match): if nothing has
changed it costs a few hundred bytes and writes nothing.

The app itself is not updated - only the broker list. Never runs automatically.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runUpdateBrokers(url, check, force)
		},
	}

	cmd.Flags().StringVar(&url, "url", broker.DefaultUpdateURL, "source URL for brokers.yaml")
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
	fmt.Printf("   %s\n", res.Path)
	fmt.Printf("   %d entries (was %d), %d changed their email address\n", res.Count, res.Before, res.EmailsChanged)
	if res.Own > 0 {
		fmt.Printf("   + %d of your own, kept (%s)\n", res.Own, broker.LocalPath())
	}
	return nil
}
