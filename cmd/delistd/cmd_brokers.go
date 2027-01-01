// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/country"
	"github.com/spf13/cobra"
)

func brokersCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:        "brokers",
		SuggestFor: []string{"list-brokers", "add-broker"}, // names until 4.0
		Short:      "List the data brokers Delistd knows about, or add one",
	}
	cmd.AddCommand(brokersListCmd(), brokersAddCmd())
	return cmd
}

func brokersListCmd() *cobra.Command {
	var regions, categories []string
	var search string
	var missingEmail, allCountries bool

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List the data brokers Delistd knows about",
		Long:  "Shows every broker a removal request can go to.",
		RunE: func(cmd *cobra.Command, args []string) error {
			printListNotice()
			return runListBrokers(regions, categories, search, missingEmail, allCountries)
		},
	}

	addRegionCategoryFlags(cmd, &regions, &categories, "Only show brokers")
	cmd.Flags().StringVar(&search, "search", "", "Only show brokers whose name or ID contains this text")
	cmd.Flags().BoolVar(&allCountries, "all-countries", false, "Also show brokers that only handle countries other than your profile's")
	cmd.Flags().BoolVar(&missingEmail, "missing-email", false, "Only show brokers with no email on file (need manual follow-up)")

	return cmd
}

func brokersAddCmd() *cobra.Command {
	var name, email, website, optOutURL, region, category string
	cmd := &cobra.Command{
		Use:   "add",
		Short: "Add a data broker that is missing from the list",
		Long: `Adds a broker to your own broker list, which list updates never overwrite.

Without flags it asks for the details. Give --name (and the other flags) to add
it without the questions, for scripts.

Example:
  delistd brokers add --name "Acme Data" --email privacy@acme.example --region eu --category marketing`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if cmd.Flags().Changed("name") {
				return addBroker(broker.Broker{Name: strings.TrimSpace(name), ID: broker.NewID(name), Email: strings.TrimSpace(email),
					Website: strings.TrimSpace(website), OptOutURL: strings.TrimSpace(optOutURL),
					Region: strings.TrimSpace(region), Category: strings.TrimSpace(category)})
			}
			return runAddBroker()
		},
	}
	fl := cmd.Flags()
	fl.StringVar(&name, "name", "", "broker name")
	fl.StringVar(&email, "email", "", "privacy or removal email")
	fl.StringVar(&website, "website", "", "website")
	fl.StringVar(&optOutURL, "opt-out-url", "", "opt-out page URL")
	fl.StringVar(&region, "region", "", "us, eu or global")
	fl.StringVar(&category, "category", "", "category, e.g. people-search, marketing, background-check")
	return cmd
}

func runListBrokers(regions, categories []string, search string, missingEmail, allCountries bool) error {
	// the list send would mail (options.broker_list / broker_file); no config is fine
	cfg, cfgErr := config.LoadWithoutPasswords(resolveConfigPath())
	var opts config.Options
	if cfgErr == nil {
		opts = cfg.Options
	}
	brokerDB, err := broker.LoadList(brokerFile, opts.BrokerFile, opts.BrokerList)
	if err != nil {
		return fmt.Errorf("failed to load brokers: %w", err)
	}

	search = strings.ToLower(strings.TrimSpace(search))

	// Like the web list, hide brokers that only handle other countries than
	// the active profile's (when there is a config and it names a country).
	profileCountry := ""
	if !allCountries {
		if cfgErr == nil {
			if p, err := resolveProfile(cfg); err == nil {
				profileCountry = p.Country
			}
		}
	}
	hidden := 0

	matched := make([]broker.Broker, 0, len(brokerDB.Brokers))
	for _, b := range brokerDB.Select(nil, regions, categories, nil, cfg.DefaultGate(categories, nil)) {
		if search != "" && !strings.Contains(strings.ToLower(b.Name), search) && !strings.Contains(strings.ToLower(b.ID), search) {
			continue
		}
		b = b.For(profileCountry)
		if missingEmail && b.Email != "" {
			continue
		}
		if !b.AppliesTo(profileCountry) {
			hidden++
			continue
		}
		matched = append(matched, b)
	}

	if len(regions) > 0 || len(categories) > 0 || search != "" || missingEmail {
		fmt.Printf("📋 Data Brokers (%d of %d total match your filters)\n", len(matched), len(brokerDB.Brokers))
	} else {
		fmt.Printf("📋 Data Brokers (%d total)\n", len(matched))
	}
	if hidden > 0 {
		fmt.Printf("🗺  %d hidden: they only handle countries other than %s (--all-countries to show them)\n", hidden, country.Display(profileCountry))
	}
	if code, ok := country.Code(profileCountry); ok && code != "US" && len(opts.Regions) == 0 {
		if all, eu := brokerDB.RegionCounts(code); all != eu {
			fmt.Printf("🧭 For %s: %d brokers with no options.regions set, %d with only [eu] (global brokers included)\n", country.Name(code), all, eu)
		}
	}
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")

	for _, b := range matched {
		fmt.Printf("\n%s [%s]\n", b.Name, b.ID)
		if b.Email != "" {
			fmt.Printf("  📧 %s\n", b.Email)
		} else {
			fmt.Printf("  📧 (none - needs manual follow-up)\n")
		}
		if b.Website != "" {
			fmt.Printf("  🌐 %s\n", b.Website)
		}
		if b.OptOutURL != "" {
			fmt.Printf("  🔗 Opt-out: %s\n", b.OptOutURL)
		}
		fmt.Printf("  🌍 Region: %s\n", b.Region)
		if len(b.Countries) > 0 {
			fmt.Printf("  🗺  Only for: %s\n", strings.Join(b.Countries, ", "))
		}
		if b.Category != "" {
			fmt.Printf("  📁 Category: %s\n", b.Category)
		}
		if b.B2B {
			fmt.Println("  💼 B2B: holds people only in their work role")
		}
	}

	return nil
}

func runAddBroker() error {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("➕ Add New Data Broker")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Println()

	b := broker.Broker{}

	b.Name = prompt(reader, "Broker name: ")
	b.ID = broker.NewID(b.Name)
	b.Email = prompt(reader, "Privacy/removal email: ")
	b.Website = prompt(reader, "Website (optional): ")
	b.OptOutURL = prompt(reader, "Opt-out URL (optional): ")
	b.Region = prompt(reader, "Region (us/eu/global): ")
	b.Category = prompt(reader, "Category (people-search/marketing/background-check): ")
	return addBroker(b)
}

// addBroker checks b and saves it: to the list file being maintained, or to
// the user's own entries.
func addBroker(b broker.Broker) error {
	if b.ID == "" {
		return fmt.Errorf("broker name is required")
	}
	if problems := b.Problems(); len(problems) > 0 {
		return fmt.Errorf("invalid broker: %s", strings.Join(problems, "; "))
	}

	brokerPath, maintaining := listFileWritePath()
	if !maintaining {
		// installed copy: your own entries file, which `delistd update` never touches
		current, err := broker.Load("")
		if err != nil {
			return fmt.Errorf("failed to load brokers: %w", err)
		}
		if current.FindByID(b.ID) != nil || current.FindByName(b.Name) != nil {
			return fmt.Errorf("%q is already in the broker list", b.Name)
		}
		if err := broker.SaveLocal(b); err != nil {
			return fmt.Errorf("failed to save: %w", err)
		}
		fmt.Println()
		fmt.Printf("✅ Added %s to your own brokers (%s)\n", b.Name, broker.LocalPath())
		fmt.Println("   Others would benefit too: https://github.com/drumandbytes/delistd/issues/new?template=broker.yml")
		return nil
	}

	var brokerDB *broker.BrokerDatabase
	if _, err := os.Stat(brokerPath); os.IsNotExist(err) {
		brokerDB = &broker.BrokerDatabase{}
	} else {
		var err error
		brokerDB, err = broker.LoadFromFile(brokerPath)
		if err != nil {
			return fmt.Errorf("failed to load brokers: %w", err)
		}
	}

	if err := brokerDB.Add(b); err != nil {
		return err
	}

	if err := brokerDB.Save(brokerPath); err != nil {
		return fmt.Errorf("failed to save brokers: %w", err)
	}

	fmt.Println()
	fmt.Printf("✅ Added %s to broker database\n", b.Name)

	return nil
}

// addRegionCategoryFlags adds --region and --category, which every command that
// works on a slice of the broker list takes; subject completes their help text.
func addRegionCategoryFlags(cmd *cobra.Command, regions, categories *[]string, subject string) {
	cmd.Flags().StringSliceVar(regions, "region", nil, subject+" in these regions: us, eu, global (comma-separated or repeated)")
	cmd.Flags().StringSliceVar(categories, "category", nil, subject+" in these categories (comma-separated or repeated)")
}
