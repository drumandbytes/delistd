// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"context"
	"fmt"
	"time"

	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/email"
	"github.com/spf13/cobra"
)

// testEmailCmd is the web setup wizard's "send a test email" step.
func testEmailCmd() *cobra.Command {
	var to string
	cmd := &cobra.Command{
		Use:   "test-email",
		Short: "Send a test email to yourself to check the mail settings",
		Long: `Send one short message through the SMTP account the active profile uses, to
the profile's own address (or --to). Nothing goes to any data broker. Use it
after 'delistd init' or 'delistd config secret' to confirm the login works.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(resolveConfigPath())
			if err != nil {
				return fmt.Errorf("failed to load config: %w", err)
			}
			profile, err := resolveProfile(cfg)
			if err != nil {
				return err
			}
			mail := cfg.EmailForProfile(profile)
			if !mail.Configured() {
				return fmt.Errorf("no email account is set up for profile %q: run 'delistd init' or set email.smtp.* with 'delistd config set'", profile.ID)
			}
			if to == "" {
				to = profile.Email
			}
			ctx, cancel := context.WithTimeout(cmd.Context(), 30*time.Second)
			defer cancel()
			res := email.NewSMTPSender(mail.SMTP, mail.From).Send(ctx, email.Message{
				To: to, From: mail.From, Subject: "Delistd Test Email",
				Body: fmt.Sprintf("Hello %s,\n\nThis is a test email from Delistd to verify your email configuration is working correctly.\n\nBest,\nDelistd", profile.FirstName),
			})
			if !res.Success {
				if res.Error == nil {
					return fmt.Errorf("test email failed")
				}
				return fmt.Errorf("test email failed: %w", res.Error)
			}
			fmt.Printf("✅ Test email sent to %s. Check the inbox (and spam folder).\n", to)
			return nil
		},
	}
	cmd.Flags().StringVar(&to, "to", "", "send to this address instead of the profile's own")
	return cmd
}
