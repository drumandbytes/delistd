// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/browser"
	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/history"
	"github.com/spf13/cobra"
)

func checkformCmd() *cobra.Command {
	var formURL string
	var brokerID string
	var pending bool
	var asJSON bool

	cmd := &cobra.Command{
		Use:   "checkform",
		Short: "See what an opt-out form asks for before you open it",
		Long: `Fetches a broker's opt-out form and lists the fields it asks for, without
filling in or submitting anything and without sending any of your details.

Use it to spot a form that wants a photo ID or a later email step before you
start, rather than finding out halfway through.

Examples:
  # Check a specific form URL
  delistd checkform --url "https://example.com/optout"

  # Check the form a broker's reply pointed at
  delistd checkform --broker spokeo

  # Check every form still waiting in the pipeline
  delistd checkform --pending

Safeguards:
  - nothing is filled in or submitted, and no personal data is sent
  - only https is fetched, only public addresses, and (with a broker) every
    redirect must stay on that broker's own domains
  - JavaScript-built forms may ask for more than is listed; it says so`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runCheckform(formURL, brokerID, pending, asJSON)
		},
	}

	cmd.Flags().StringVar(&formURL, "url", "", "The opt-out form URL to inspect")
	cmd.Flags().StringVar(&brokerID, "broker", "", "Inspect the form a broker's reply pointed at (by broker ID)")
	cmd.Flags().BoolVar(&pending, "pending", false, "Inspect every form still waiting in the pipeline")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print the findings as JSON")

	return cmd
}

func runCheckform(formURL, brokerID string, pending, asJSON bool) error {
	cfg, err := config.Load(resolveConfigPath())
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}
	activeProfile, err := resolveProfile(cfg)
	if err != nil {
		return err
	}
	brokerDB, err := broker.LoadList(brokerFile, cfg.Options.BrokerFile, cfg.Options.BrokerList)
	if err != nil {
		return fmt.Errorf("failed to load brokers: %w", err)
	}
	store, err := openHistoryStore(history.DBPathFor(resolveConfigPath()))
	if err != nil {
		return fmt.Errorf("failed to initialize history: %w", err)
	}
	defer func() { _ = store.Close() }()

	links, err := storedLinksFor(store, activeProfile.ID, "form_required", formURL, brokerID, pending, history.PipelineFormFilled,
		func(r history.BrokerResponse) string { return r.FormURL }, "no form URL found for broker")
	if err != nil {
		return err
	}
	if len(links) == 0 {
		fmt.Println("✅ No forms to check")
		return nil
	}

	var inspections []*browser.FormInspection
	for _, link := range links {
		inspector := browser.NewFormInspector(domainsFor(brokerDB, link.BrokerID))
		ins, err := inspector.Inspect(link.URL)
		if err != nil {
			ins = &browser.FormInspection{URL: link.URL, Builder: "unknown", Note: "could not fetch: " + err.Error()}
		}
		inspections = append(inspections, ins)
	}

	if asJSON {
		out, err := json.MarshalIndent(inspections, "", "  ")
		if err != nil {
			return err
		}
		fmt.Println(string(out))
		return nil
	}

	fmt.Println("🔎 Form Check")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	for i, ins := range inspections {
		fmt.Println()
		if len(links) > 1 {
			fmt.Printf("[%d/%d] %s\n", i+1, len(inspections), links[i].BrokerID)
		}
		printInspection(ins)
	}
	return nil
}

func printInspection(ins *browser.FormInspection) {
	fmt.Printf("URL:     %s\n", truncate(ins.URL, 70))
	fmt.Printf("Builder: %s\n", ins.Builder)
	flags := []string{}
	if ins.NeedsID {
		flags = append(flags, "⚠ wants a photo/government ID")
	}
	if ins.NeedsEmailConfirmation {
		flags = append(flags, "✉ has a later email-confirmation step")
	}
	if len(flags) > 0 {
		fmt.Printf("Heads-up: %s\n", strings.Join(flags, "; "))
	}
	if len(ins.Fields) == 0 {
		fmt.Println("Fields:  none detected")
	} else {
		fmt.Printf("Fields (%d):\n", len(ins.Fields))
		for _, f := range ins.Fields {
			req := ""
			if f.Required {
				req = " (required)"
			}
			name := f.Label
			if name == "" {
				name = f.Name
			}
			fmt.Printf("  - %-28s [%s]%s\n", truncate(name, 28), f.Type, req)
		}
	}
	if ins.Note != "" {
		fmt.Printf("Note:    %s\n", ins.Note)
	}
}
