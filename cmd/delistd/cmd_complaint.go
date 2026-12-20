// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/complaint"
	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/evidence"
	"github.com/drumandbytes/delistd/internal/history"
	emailtmpl "github.com/drumandbytes/delistd/internal/template"
	"github.com/spf13/cobra"
)

func complaintCmd() *cobra.Command {
	var (
		lang   string
		outDir string
	)
	cmd := &cobra.Command{
		Use:   "complaint [broker-id...]",
		Short: "Draft a GDPR Article 77 complaint for each controller that ignored you",
		Long: `Write one ready-to-send complaint per controller to your data protection
authority (GDPR Article 77; UK GDPR for the Information Commission (ICO)). With no arguments it covers
every broker past the one-month response deadline with no substantive reply;
name broker IDs to pick them yourself.

The text is written in the authority's language where a translation exists
(--lang overrides; "en" forces English). Translations are drafts: the
authority may not accept every language, so check its site and send the
English version if in doubt. Attach the evidence report from 'delistd export'.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runComplaint(args, lang, outDir)
		},
	}
	cmd.Flags().StringVar(&lang, "lang", "", "language code (default: the authority's; en to force English)")
	cmd.Flags().StringVarP(&outDir, "output", "o", ".", "directory to write the complaint files to")
	return cmd
}

func runComplaint(ids []string, lang, outDir string) error {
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
	engine, err := emailtmpl.NewEngine()
	if err != nil {
		return fmt.Errorf("failed to init template engine: %w", err)
	}
	if err := engine.UseConfig(cfg); err != nil {
		return fmt.Errorf("custom template: %w", err)
	}

	now := time.Now()
	report := evidence.Build(activeProfile.Profile, requests, responses, brokerDB, engine, time.Time{}, now)
	files, lang, err := complaint.Generate(&report, ids, lang, now, cfg.Options.EnglishCopyFor(config.CopyComplaint))
	if err != nil {
		return err
	}
	if len(files) == 0 {
		if len(ids) > 0 {
			return fmt.Errorf("no history for %s", strings.Join(ids, ", "))
		}
		fmt.Println("No broker is past the response deadline without a substantive reply.")
		return nil
	}

	if err := os.MkdirAll(outDir, 0o700); err != nil {
		return err
	}
	if w := complaint.Warning(&report); w != "" {
		fmt.Println("Warning: " + w)
	}
	fmt.Printf("Complaints to %s (%s)\n", files[0].Authority, lang)
	for _, f := range files {
		path := filepath.Join(outDir, f.Name)
		// Contains the data subject's identity details.
		if err := os.WriteFile(path, []byte(f.Text), 0o600); err != nil {
			return fmt.Errorf("failed to write %s: %w", path, err)
		}
		fmt.Printf("   %s\n", path)
	}
	for _, f := range files {
		if f.Phone {
			fmt.Println("The delistd-phone-memo files are notes to read out when you call the Japanese PPC; there is nothing to send.")
			break
		}
	}
	fmt.Println("Attach the evidence report ('delistd export') and send each letter through the authority's complaint form or email.")
	return nil
}
