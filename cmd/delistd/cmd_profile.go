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
	"github.com/drumandbytes/delistd/internal/dpa"
	"github.com/spf13/cobra"
)

func profileCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "profile",
		Short: "Manage multiple profiles (e.g. separate household members)",
		Long: `Most installs only ever need one profile - the one set up by 'delistd init'.
Use these subcommands only if you want to send removal requests for more
than one identity (e.g. a spouse or family member) from this same install,
sharing one config file, broker database, and inbox.`,
	}

	cmd.AddCommand(profileListCmd())
	cmd.AddCommand(profileAddCmd())
	cmd.AddCommand(profileEditCmd())
	cmd.AddCommand(profileRemoveCmd())

	return cmd
}

func profileListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List configured profiles",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runProfileList()
		},
	}
}

func profileAddCmd() *cobra.Command {
	var f profileFlags
	cmd := &cobra.Command{
		Use:   "add",
		Short: "Add a new named profile",
		Long: `Add a new named profile to the config file, so you can send removal
requests, check status, etc. for a second identity via --profile <id>.

Without flags it asks the questions. Give --id and the flags below to add the
profile without them, for scripts. --id, --first-name, --last-name and --email
are then required. A profile can have its own mail account (--mail-provider,
--mail-address, --mail-password-stdin ...).

Example:
  delistd profile add --id spouse --first-name Ana --last-name Berzina --email ana@example.org --country Latvia`,
		RunE: func(cmd *cobra.Command, args []string) error {
			f.collect(cmd)
			if f.any() {
				return runProfileAddFlags(f)
			}
			return runProfileAdd()
		},
	}
	f.register(cmd, true)
	return cmd
}

func profileEditCmd() *cobra.Command {
	var f profileFlags
	cmd := &cobra.Command{
		Use:   "edit <id>",
		Short: "Edit an existing profile's details",
		Long: `Interactively update a profile's name, email, and address fields. The
profile's ID itself can't be changed here - it's stored verbatim in
history.db, so changing it would orphan that profile's existing send
history.

Give any of the flags below to change just those fields without the
questions, for scripts. An empty value clears the field.

Examples:
  delistd profile edit default --date-of-birth 1990-04-23
  delistd profile edit default --other-emails "old@example.org, older@example.org"
  delistd profile edit spouse --previous-addresses "1 Old St, Riga; 2 Older St, Tartu"`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			f.collect(cmd)
			return runProfileEdit(args[0], f)
		},
	}
	f.register(cmd, false)
	return cmd
}

func profileRemoveCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "remove <id>",
		Aliases: []string{"rm", "delete"},
		Short:   "Remove a profile",
		Long: `Removes a profile from the config file. This does not delete its existing
send history - removal_requests rows stay in history.db tagged with the
now-orphaned profile ID, and become visible again if a profile with the
same ID is re-added. You can't remove the only configured profile.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runProfileRemove(args[0])
		},
	}
}

func runProfileList() error {
	cfg, err := config.Load(resolveConfigPath())
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	profiles := cfg.GetProfiles()

	fmt.Println("👤 Configured Profiles")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	for _, p := range profiles {
		fmt.Printf("\n%s\n", p.ID)
		fmt.Printf("  %s <%s>\n", p.FullName(), p.Email)
	}
	fmt.Println()

	if len(profiles) == 1 {
		fmt.Println("Only one profile configured - --profile can be omitted anywhere.")
	} else {
		fmt.Println("Use --profile <id> on send/status/monitor/pipeline/fill/confirm/mark-bounced to select one.")
	}

	return nil
}

func runProfileAddFlags(f profileFlags) error {
	for name, v := range map[string]string{"--id": f.id, "--first-name": f.first, "--last-name": f.last, "--email": f.email} {
		if strings.TrimSpace(v) == "" {
			return fmt.Errorf("%s is required when adding a profile with flags", name)
		}
	}
	id := config.SlugifyID(strings.TrimSpace(f.id))
	if id == "" {
		return fmt.Errorf("--id must contain letters or digits")
	}
	np := config.NamedProfile{ID: id}
	if err := f.apply(&np); err != nil {
		return err
	}
	var err error
	if np.Mail, err = f.mail(nil); err != nil {
		return err
	}
	configPath := resolveConfigPath()
	var saved *config.Config
	if err := config.Update(configPath, func(cfg *config.Config) error {
		saved = cfg
		profiles := cfg.GetProfiles()
		for _, p := range profiles {
			if strings.EqualFold(p.ID, id) {
				return fmt.Errorf("profile %q already exists", id)
			}
		}
		cfg.Profiles = append(profiles, np)
		return nil
	}); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}
	fmt.Printf("✅ Added profile %q\nUse it with: delistd send --profile %s\n", id, id)
	printOutsideRegionsNote(saved, np.Country)
	return nil
}

func runProfileAdd() error {
	reader := bufio.NewReader(os.Stdin)
	configPath := resolveConfigPath()

	cfg, err := config.Load(configPath)
	if err != nil {
		return fmt.Errorf("failed to load config (run 'delistd init' first): %w", err)
	}

	existingProfiles := cfg.GetProfiles()

	fmt.Println("➕ Add Profile")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Println()

	rawID := strings.TrimSpace(prompt(reader, "Profile ID (short, unique, e.g. 'spouse', 'kid1'): "))
	if rawID == "" {
		return fmt.Errorf("profile ID is required")
	}
	// same charset rule as web-generated IDs (non-ASCII breaks the profile cookie)
	id := config.SlugifyID(rawID)
	for _, p := range existingProfiles {
		if strings.EqualFold(p.ID, id) {
			return fmt.Errorf("profile %q already exists", id)
		}
	}

	np := config.NamedProfile{ID: id}
	np.FirstName = prompt(reader, "First name: ")
	np.MiddleName = prompt(reader, "Middle name (optional): ")
	np.LastName = prompt(reader, "Last name: ")
	np.Email = prompt(reader, "Email address: ")
	np.Address = prompt(reader, "Street address (optional): ")
	np.City = prompt(reader, "City (optional): ")
	np.State = prompt(reader, "State/Province (optional): ")
	np.ZipCode = prompt(reader, "ZIP/Postal code (optional): ")
	np.Country = promptCountry(reader, "Country (optional)", "")
	np.Phone = prompt(reader, "Phone number (optional): ")
	np.Mail = promptMailOverride(reader, nil)

	// re-read under the lock: serve or auto may have saved while we prompted
	if err := config.Update(configPath, func(cfg *config.Config) error {
		profiles := cfg.GetProfiles()
		for _, p := range profiles {
			if strings.EqualFold(p.ID, id) {
				return fmt.Errorf("profile %q already exists", id)
			}
		}
		cfg.Profiles = append(profiles, np)
		return nil
	}); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	fmt.Println()
	fmt.Printf("✅ Added profile %q\n", id)
	printOutsideRegionsNote(cfg, np.Country)
	fmt.Printf("Use it with: delistd send --profile %s\n", id)

	return nil
}

func runProfileEdit(id string, flags profileFlags) error {
	reader := bufio.NewReader(os.Stdin)
	configPath := resolveConfigPath()

	cfg, err := config.Load(configPath)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	existing, err := cfg.GetProfile(id)
	if err != nil {
		return err
	}

	if flags.any() {
		updated := existing
		if err := flags.apply(&updated); err != nil {
			return err
		}
		if updated.Mail, err = flags.mail(existing.Mail); err != nil {
			return err
		}
		return saveEditedProfile(configPath, existing.ID, updated)
	}

	fmt.Printf("✏️  Edit Profile %q\n", existing.ID)
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Println("Press Enter on any question to keep its current value, shown in [brackets].")
	fmt.Println()

	updated := existing
	updated.FirstName = promptWithDefault(reader, "First name", existing.FirstName)
	updated.MiddleName = promptWithDefault(reader, "Middle name (optional)", existing.MiddleName)
	updated.LastName = promptWithDefault(reader, "Last name", existing.LastName)
	updated.Email = promptWithDefault(reader, "Email address", existing.Email)
	updated.Address = promptWithDefault(reader, "Street address (optional)", existing.Address)
	updated.City = promptWithDefault(reader, "City (optional)", existing.City)
	updated.State = promptWithDefault(reader, "State/Province (optional)", existing.State)
	updated.ZipCode = promptWithDefault(reader, "ZIP/Postal code (optional)", existing.ZipCode)
	updated.Country = promptCountry(reader, "Country (optional)", existing.Country)
	updated.Phone = promptWithDefault(reader, "Phone number (optional)", existing.Phone)
	updated.DateOfBirth = promptWithDefault(reader, "Date of birth, YYYY-MM-DD (optional)", existing.DateOfBirth)
	updated.NameVariants = splitAndTrim(promptWithDefault(reader,
		"Other spellings of the name - comma separated (optional)", strings.Join(existing.NameVariants, ", ")))
	updated.AdditionalEmails = splitAndTrim(promptWithDefault(reader,
		"Other email addresses used - comma separated (optional)", strings.Join(existing.AdditionalEmails, ", ")))
	updated.PreviousAddresses = splitAndTrimBy(promptWithDefault(reader,
		"Previous addresses - semicolon separated (optional)", strings.Join(existing.PreviousAddresses, "; ")), ";")
	updated.AdditionalPhones = splitAndTrim(promptWithDefault(reader,
		"Other phone numbers used - comma separated (optional)", strings.Join(existing.AdditionalPhones, ", ")))
	ids, err := promptAdvertisingIDs(reader, existing.AdvertisingIDs)
	if err != nil {
		return err
	}
	updated.AdvertisingIDs = ids
	updated.Mail = promptMailOverride(reader, existing.Mail)

	return saveEditedProfile(configPath, existing.ID, updated)
}

// saveEditedProfile swaps the stored profile for updated, under the config lock.
func saveEditedProfile(configPath, id string, updated config.NamedProfile) error {
	if err := config.Update(configPath, func(cfg *config.Config) error {
		profiles := append([]config.NamedProfile(nil), cfg.GetProfiles()...)
		for i, p := range profiles {
			if strings.EqualFold(p.ID, id) {
				profiles[i] = updated
			}
		}
		cfg.Profiles = profiles
		return nil
	}); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	fmt.Println()
	fmt.Printf("✅ Updated profile %q\n", id)
	return nil
}

func runProfileRemove(id string) error {
	reader := bufio.NewReader(os.Stdin)
	configPath := resolveConfigPath()

	cfg, err := config.Load(configPath)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	profiles := cfg.GetProfiles()
	if len(profiles) <= 1 {
		return fmt.Errorf("can't remove the only configured profile")
	}

	existing, err := cfg.GetProfile(id)
	if err != nil {
		return err
	}

	answer := prompt(reader, fmt.Sprintf(
		"Remove profile %q (%s <%s>)? This does not delete its existing send history - just the profile itself. Type 'yes' to confirm: ",
		existing.ID, existing.FullName(), existing.Email,
	))
	if strings.ToLower(strings.TrimSpace(answer)) != "yes" {
		fmt.Println("Cancelled.")
		return nil
	}

	if err := config.Update(configPath, func(cfg *config.Config) error {
		profiles := cfg.GetProfiles()
		if len(profiles) <= 1 {
			return fmt.Errorf("can't remove the only configured profile")
		}
		remaining := make([]config.NamedProfile, 0, len(profiles)-1)
		for _, p := range profiles {
			if !strings.EqualFold(p.ID, existing.ID) {
				remaining = append(remaining, p)
			}
		}
		cfg.Profiles = remaining
		return nil
	}); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	fmt.Printf("✅ Removed profile %q\n", existing.ID)

	return nil
}

// promptMailOverride optionally sets a dedicated account (SMTP + IMAP, any
// provider preset) for one profile. nil = share the top-level blocks.
func promptMailOverride(reader *bufio.Reader, existing *config.MailConfig) *config.MailConfig {
	fmt.Println()
	existingAddr := ""
	if existing != nil && existing.Email != nil {
		existingAddr = existing.Email.From
	}

	if existingAddr != "" {
		answer := strings.ToLower(strings.TrimSpace(prompt(reader, fmt.Sprintf(
			"This profile has its own email account (%s). Keep it? Enter to keep, 'change' to replace it, or 'remove' to go back to the shared account: ", existingAddr))))
		switch answer {
		case "", "keep":
			return existing
		case "remove":
			return nil
		}
		// Anything else (including "change") falls through to re-entering it below.
	} else {
		answer := strings.ToLower(strings.TrimSpace(prompt(reader,
			"Use a separate email account for this profile's sends and reply monitoring, instead of the shared one? (y/N): ")))
		if !strings.HasPrefix(answer, "y") {
			return nil
		}
	}

	var prev config.EmailConfig
	if existing != nil && existing.Email != nil {
		prev = *existing.Email
	}
	e, inbox := promptMailAccount(reader, "", prev)
	// SES and IMAP-less custom accounts are send-only: replies stay on the shared inbox.
	return &config.MailConfig{Email: &e, Inbox: inbox}
}

// promptAdvertisingIDs asks for label=id pairs and re-asks on a bad entry, so
// the other answers aren't lost. The IDs are only used by `pipeline reply-adid`,
// never in requests.
func promptAdvertisingIDs(reader *bufio.Reader, existing []config.AdvertisingID) ([]config.AdvertisingID, error) {
	cur := config.FormatAdvertisingIDs(existing, ", ")
	for {
		ids, err := config.ParseAdvertisingIDs(promptWithDefault(reader,
			"Mobile advertising IDs as label=id, comma separated (optional; only sent to a broker that asks for one)", cur), ",")
		if err == nil {
			return ids, nil
		}
		fmt.Println("  " + err.Error())
		if _, peek := reader.Peek(1); peek != nil { // no more input: give up rather than loop
			return nil, err
		}
	}
}

// printOutsideRegionsNote warns that the shared region settings also limit a profile outside Europe.
func printOutsideRegionsNote(cfg *config.Config, profileCountry string) {
	if broker.EUOnly(cfg.Options.Regions) && profileCountry != "" && !dpa.InGDPRArea(profileCountry) {
		fmt.Println("Note: options.regions is eu, so this profile is emailed only to brokers that handle European or worldwide data.")
		fmt.Println("Regions apply to every profile. To email every broker: delistd config set options.regions \"\"")
	}
}
