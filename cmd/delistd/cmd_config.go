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
Mail passwords, OAuth sign-in and profiles keep their own commands:
'init', 'passphrase', 'oauth' and 'profile'.

Examples:
  delistd config list
  delistd config get options.rate_limit_ms
  delistd config set options.regions eu,global
  delistd config set inbox.folder Brokers`,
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
	path := resolveConfigPath()
	if _, err := os.Stat(path); err != nil {
		return fmt.Errorf("no config at %s (run `delistd init` first)", path)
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
