// Bind a config to the PersistentFlags of a root command with subcommands.
package main

//go:generate go tool configulator -type Config -flags pflag

import (
	"context"
	"fmt"
	"io"
	"os"

	configulator "github.com/USA-RedDragon/configulator/v2"
	cpflag "github.com/USA-RedDragon/configulator/v2/flags/pflag"
	"github.com/goccy/go-yaml"
	"github.com/spf13/cobra"
)

type Config struct {
	LogLevel string `name:"log-level" default:"info" description:"log level"`
	HTTP     HTTP   `name:"http"`
}

type HTTP struct {
	Host string `name:"host" default:"localhost" description:"listen address"`
	Port uint16 `name:"port" default:"8080" description:"listen port"`
}

func (c Config) Validate() error { return nil }

func load(cmd *cobra.Command) (*Config, error) {
	c, err := configulator.FromContext[Config](cmd.Context())
	if err != nil {
		return nil, err
	}
	return c.Load()
}

// docgen:region root
func newRoot(persistent bool, getenv configulator.Getenv) *cobra.Command {
	root := &cobra.Command{
		Use:           "myapp",
		Short:         "A program with subcommands",
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	serve := &cobra.Command{
		Use:   "serve",
		Short: "Print the address the server would listen on",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, err := load(cmd)
			if err != nil {
				return err
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "serve on %s:%d\n", cfg.HTTP.Host, cfg.HTTP.Port)
			return err
		},
	}
	serve.Flags().Bool("tls", false, "serve over TLS")

	show := &cobra.Command{
		Use:   "show [key]",
		Short: "Print the loaded config",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, err := load(cmd)
			if err != nil {
				return err
			}
			_, err = fmt.Fprint(cmd.OutOrStdout(), cfg.PrintConfig())
			return err
		},
	}
	root.AddCommand(serve, show)

	c := configulator.New(ConfigSchema()).
		WithEnvironmentVariables(&configulator.EnvironmentVariableOptions{Prefix: "MYAPP_"}).
		WithFile(&configulator.FileOptions{
			Search:   []string{"config.yaml"},
			Decoders: configulator.Decoders{".yaml": yaml.Unmarshal},
		}).
		WithEnviron(getenv)
	flags := root.Flags()
	if persistent {
		flags = root.PersistentFlags()
	}
	cpflag.Bind(c, flags, ConfigPFlagHooks(), nil)

	root.SetContext(c.WithContext(context.Background()))
	return root
}

// docgen:end

func run(args []string, persistent bool, getenv configulator.Getenv, out io.Writer) error {
	root := newRoot(persistent, getenv)
	root.SetArgs(args)
	root.SetOut(out)
	root.SetErr(out)
	return root.Execute()
}

func main() {
	if err := run(os.Args[1:], os.Getenv("MYAPP_FLAT") == "", os.LookupEnv, os.Stdout); err != nil {
		fmt.Fprintln(os.Stdout, "myapp:", err)
	}
}
