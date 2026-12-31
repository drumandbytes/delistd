// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/evidence"
	"github.com/drumandbytes/delistd/internal/history"
	emailtmpl "github.com/drumandbytes/delistd/internal/template"
	"github.com/spf13/cobra"
)

func exportCmd() *cobra.Command {
	var (
		output string
		format string
		since  string
	)

	cmd := &cobra.Command{
		Use:   "export",
		Short: "Export an evidence report of every removal request and response",
		Long: `Build a single document recording, per broker: what removal request was
sent (date, recipient, legal basis, a reconstruction of the email), what the
broker replied and when, the current pipeline stage, and whether the statutory
response deadline has passed with no substantive reply.

Intended as the attachment for a complaint to a data protection authority or to
noyb.eu when a controller ignores a GDPR Article 17 request. HTML opens in a
browser and prints to PDF; JSON is the same data unformatted.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runExport(exportOptions{output: output, format: format, since: since})
		},
	}

	cmd.Flags().StringVarP(&output, "output", "o", "", "output file (default: delistd-evidence-<profile>-<date>.<ext>)")
	cmd.Flags().StringVar(&format, "format", "html", "output format: html or json")
	cmd.Flags().StringVar(&since, "since", "", "only include requests sent on or after this date (YYYY-MM-DD)")

	return cmd
}

type exportOptions struct {
	output string
	format string
	since  string
}

func runExport(opts exportOptions) error {
	switch opts.format {
	case "html", "json":
	default:
		return fmt.Errorf("unknown --format %q (want html or json)", opts.format)
	}

	var sinceTime time.Time
	if opts.since != "" {
		t, err := time.Parse("2006-01-02", opts.since)
		if err != nil {
			return fmt.Errorf("invalid --since %q (want YYYY-MM-DD): %w", opts.since, err)
		}
		sinceTime = t
	}

	cfg, err := config.LoadWithoutPasswords(resolveConfigPath())
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	activeProfile, err := resolveProfile(cfg)
	if err != nil {
		return err
	}

	store, err := openHistoryStore(history.DBPathFor(resolveConfigPath()))
	if err != nil {
		return fmt.Errorf("failed to open history: %w", err)
	}
	defer func() { _ = store.Close() }()

	requests, err := store.GetAllRequests(activeProfile.ID)
	if err != nil {
		return fmt.Errorf("failed to read requests: %w", err)
	}
	responses, err := store.GetBrokerResponsesForExport(activeProfile.ID)
	if err != nil {
		return fmt.Errorf("failed to read responses: %w", err)
	}

	brokerDB, err := broker.LoadList(brokerFile, cfg.Options.BrokerFile, cfg.Options.BrokerList)
	if err != nil {
		return fmt.Errorf("failed to load brokers: %w", err)
	}
	checks, err := store.ListingChecks(activeProfile.ID, "")
	if err != nil {
		return fmt.Errorf("failed to read listing checks: %w", err)
	}
	engine, err := emailtmpl.NewEngine()
	if err != nil {
		return fmt.Errorf("failed to init template engine: %w", err)
	}
	if err := engine.UseConfig(cfg); err != nil {
		return fmt.Errorf("custom template: %w", err)
	}

	report := evidence.Build(activeProfile.Profile, requests, responses, brokerDB, engine, sinceTime, time.Now())

	report.ListingChecks = checks

	path := opts.output
	if path == "" {
		ext := opts.format
		path = fmt.Sprintf("delistd-evidence-%s-%s.%s", activeProfile.ID, time.Now().Format("2006-01-02"), ext)
	}

	write := evidence.WriteHTML
	if opts.format == "json" {
		write = evidence.WriteJSON
	}
	if err := writeReport(path, report, write); err != nil {
		return fmt.Errorf("failed to write %s: %w", path, err)
	}

	fmt.Println("📄 Evidence report written")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	if len(cfg.GetProfiles()) > 1 {
		fmt.Printf("👤 Profile: %s\n", activeProfile.ID)
	}
	fmt.Printf("   File:     %s\n", path)
	fmt.Printf("   Brokers:  %d contacted, %d replied\n", report.Summary.BrokersContacted, report.Summary.BrokersResponded)
	fmt.Printf("   Requests: %d sent, %d failed\n", report.Summary.Sent, report.Summary.Failed)
	if n := len(report.Summary.PastDeadline); n > 0 {
		fmt.Printf("   ⚠️  %d broker(s) past the response deadline with no substantive reply:\n", n)
		for _, name := range report.Summary.PastDeadline {
			fmt.Printf("        - %s\n", name)
		}
		if report.Authority != nil {
			fmt.Printf("   Complain to: %s\n", report.Authority.Describe())
		}
	}
	return nil
}

// writeReport creates or overwrites path. It writes in place, not through a
// temporary file, so -o /dev/stdout keeps working.
func writeReport(path string, report evidence.EvidenceReport, write func(io.Writer, evidence.EvidenceReport) error) error {
	// The report contains the data subject's identity details - same 0600 as
	// every other personal-data file this tool writes.
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	w := bufio.NewWriter(f)
	err = write(w, report)
	if err == nil {
		err = w.Flush()
	}
	return errors.Join(err, f.Close())
}
