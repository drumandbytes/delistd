// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"fmt"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/drumandbytes/delistd/internal/config"
	emailtmpl "github.com/drumandbytes/delistd/internal/template"
)

func configCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Read and change settings without editing config.yaml",
		Long: `Read and change the settings in config.yaml (the same ones as the web UI's
Settings page). Lists are comma-separated; an empty value clears a setting.
List settings also take 'add' and 'rm' for one entry. Mail passwords are
set with 'config secret' (hidden prompt, or one line on stdin, never an
argument). OAuth sign-in and profiles keep their own commands: 'oauth' and
'profile'.

Examples:
  delistd config list
  delistd config get options.rate_limit_ms
  delistd config set options.regions eu,global
  delistd config set inbox.folder Brokers
  delistd config add options.excluded_brokers spokeo
  delistd config rm options.excluded_brokers spokeo
  delistd config secret email.smtp.password`,
	}
	cmd.AddCommand(
		&cobra.Command{
			Use: "list", Short: "Show every setting and its value", Args: cobra.NoArgs,
			RunE: func(*cobra.Command, []string) error { return runConfigList() },
		},
		&cobra.Command{
			Use: "get <key>", Short: "Print one setting's value", Args: cobra.ExactArgs(1),
			RunE: func(_ *cobra.Command, args []string) error { return runConfigGet(args[0]) },
		},
		&cobra.Command{
			Use: "set <key> <value>", Short: "Change one setting", Args: cobra.ExactArgs(2),
			RunE: func(_ *cobra.Command, args []string) error { return runConfigSet(args[0], args[1]) },
		},
		&cobra.Command{
			Use: "add <list-key> <value>", Short: "Add one entry to a list setting", Args: cobra.ExactArgs(2),
			RunE: func(_ *cobra.Command, args []string) error { return runConfigListEdit(args[0], args[1], true) },
		},
		&cobra.Command{
			Use: "rm <list-key> <value>", Short: "Remove one entry from a list setting", Args: cobra.ExactArgs(2),
			RunE: func(_ *cobra.Command, args []string) error { return runConfigListEdit(args[0], args[1], false) },
		},
		&cobra.Command{
			Use: "secret <email.smtp.password|inbox.password>", Short: "Set a mail password from a hidden prompt or stdin", Args: cobra.ExactArgs(1),
			RunE: func(_ *cobra.Command, args []string) error { return runConfigSecret(args[0]) },
		},
	)
	return cmd
}

func configKey(name string) (config.Key, error) {
	if k, ok := config.LookupKey(name); ok {
		return k, nil
	}
	var near []string
	for _, k := range config.Keys {
		if strings.HasPrefix(k.Name, name) || strings.HasPrefix(name, strings.SplitN(k.Name, ".", 2)[0]+".") {
			near = append(near, k.Name)
		}
	}
	msg := fmt.Sprintf("unknown setting %q (run `delistd config list`)", name)
	if len(near) > 0 {
		msg += "; did you mean " + strings.Join(near, ", ")
	}
	return config.Key{}, fmt.Errorf("%s", msg)
}

func existingConfigPath() (string, error) {
	path := resolveConfigPath()
	if _, err := os.Stat(path); err != nil {
		return "", fmt.Errorf("no config at %s (run `delistd init` first)", path)
	}
	return path, nil
}

func loadConfigForRead() (*config.Config, error) {
	cfg, err := config.LoadWithoutPasswords(resolveConfigPath())
	if err != nil {
		return nil, fmt.Errorf("%w (run `delistd init` first)", err)
	}
	return cfg, nil
}

func runConfigList() error {
	cfg, err := loadConfigForRead()
	if err != nil {
		return err
	}
	tw := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	for _, k := range config.Keys {
		v := k.Get(cfg)
		if v == "" {
			v = "-"
		}
		_, _ = fmt.Fprintf(tw, "%s\t%s\t# %s\n", k.Name, v, k.Help)
	}
	return tw.Flush()
}

func runConfigGet(name string) error {
	k, err := configKey(name)
	if err != nil {
		return err
	}
	cfg, err := loadConfigForRead()
	if err != nil {
		return err
	}
	fmt.Println(k.Get(cfg))
	return nil
}

func runConfigSet(name, value string) error {
	k, err := configKey(name)
	if err != nil {
		return err
	}
	if k.Name == "options.custom_template" && strings.TrimSpace(value) != "" {
		if err := emailtmpl.CheckCustom(value); err != nil {
			return fmt.Errorf("custom template: %w", err)
		}
	}
	path, err := existingConfigPath()
	if err != nil {
		return err
	}
	if err := config.Update(path, func(c *config.Config) error { return k.Set(c, value) }); err != nil {
		return fmt.Errorf("%s: %w", k.Name, err)
	}
	cfg, err := config.LoadWithoutPasswords(path)
	if err != nil {
		return err
	}
	fmt.Printf("%s = %s\n", k.Name, k.Get(cfg))
	return nil
}

// runConfigListEdit adds or removes one entry of a list setting, matching
// entries without regard to case, and leaves the others as they are.
func runConfigListEdit(name, value string, add bool) error {
	k, err := configKey(name)
	if err != nil {
		return err
	}
	if k.Type != config.KeyList {
		return fmt.Errorf("%s is not a list setting; use `delistd config set`", k.Name)
	}
	value = strings.TrimSpace(value)
	if value == "" || strings.Contains(value, ",") {
		return fmt.Errorf("give exactly one entry")
	}
	path, err := existingConfigPath()
	if err != nil {
		return err
	}
	err = config.Update(path, func(c *config.Config) error {
		var kept []string
		found := false
		for _, e := range strings.Split(k.Get(c), ",") {
			if e = strings.TrimSpace(e); e == "" {
				continue
			}
			if strings.EqualFold(e, value) {
				found = true
				if !add {
					continue
				}
			}
			kept = append(kept, e)
		}
		if add && !found {
			kept = append(kept, value)
		}
		if !add && !found {
			return fmt.Errorf("%q is not in the list", value)
		}
		return k.Set(c, strings.Join(kept, ","))
	})
	if err != nil {
		return fmt.Errorf("%s: %w", k.Name, err)
	}
	cfg, err := config.LoadWithoutPasswords(path)
	if err != nil {
		return err
	}
	fmt.Printf("%s = %s\n", k.Name, k.Get(cfg))
	return nil
}

// secretKeys are the settings `config secret` writes, with where the
// password lives and what makes it moot.
var secretKeys = map[string]func(*config.Config) (password *string, auth string){
	"email.smtp.password": func(c *config.Config) (*string, string) { return &c.Email.SMTP.Password, c.Email.SMTP.Auth },
	"inbox.password":      func(c *config.Config) (*string, string) { return &c.Inbox.Password, c.Inbox.Auth },
}

// runConfigSecret reads a password without echo (or one line from a pipe) so
// it never lands in the shell history or the process list.
func runConfigSecret(name string) error {
	if _, ok := secretKeys[name]; !ok {
		return fmt.Errorf("%q is not a password setting (use email.smtp.password or inbox.password)", name)
	}
	value, err := readSecret(name + ": ")
	if err != nil {
		line, rerr := readStdinLine()
		if rerr != nil {
			return fmt.Errorf("read the password from a terminal or pipe it on stdin: %w", rerr)
		}
		value = line
	}
	value = strings.TrimRight(value, "\r\n")
	if value == "" {
		return fmt.Errorf("an empty password was not saved")
	}
	path, err := existingConfigPath()
	if err != nil {
		return err
	}
	err = config.Update(path, func(c *config.Config) error {
		pw, auth := secretKeys[name](c)
		if auth == config.AuthOAuth2 {
			return fmt.Errorf("this account signs in with OAuth; use `delistd oauth login`")
		}
		*pw = value
		return nil
	})
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	fmt.Printf("%s saved\n", name)
	return nil
}
