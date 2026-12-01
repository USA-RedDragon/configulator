// Bind a config to a cobra command with cpflag.Bind and read it in RunE.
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
	LogLevel string `name:"log-level" short:"l" default:"info" description:"log level"`
	HTTP     HTTP   `name:"http"`
	Token    string `name:"token" default:"changeme" secret:"true" description:"API token"`
}

type HTTP struct {
	Host string `name:"host" default:"localhost" description:"listen address"`
	Port uint16 `name:"port" short:"p" default:"8080" description:"listen port"`
}

func (c Config) Validate() error { return nil }

// docgen:region command
func newCommand(pitfall string, getenv configulator.Getenv, readFile func(string) ([]byte, error)) *cobra.Command {
	cmd := &cobra.Command{
		Use:           "myapp",
		Short:         "Print the loaded config",
		SilenceUsage:  true,
		SilenceErrors: pitfall != "cobra-errors",
		RunE: func(cmd *cobra.Command, _ []string) error {
			c, err := configulator.FromContext[Config](cmd.Context())
			if err != nil {
				return err
			}
			cfg, err := c.Load()
			if err != nil {
				return err
			}
			_, err = fmt.Fprint(cmd.OutOrStdout(), cfg.PrintConfig())
			return err
		},
	}

	c := configulator.New(ConfigSchema()).
		WithEnvironmentVariables(&configulator.EnvironmentVariableOptions{Prefix: "MYAPP_"}).
		WithFile(&configulator.FileOptions{
			Search:   []string{"config.yaml"},
			Decoders: configulator.Decoders{".yaml": yaml.Unmarshal, ".yml": yaml.Unmarshal},
		}).
		WithEnviron(getenv).
		WithReadFile(readFile)
	cpflag.Bind(c, cmd.Flags(), ConfigPFlagHooks(), nil)

	if pitfall != "no-context" {
		cmd.SetContext(c.WithContext(context.Background()))
	}
	return cmd
}

// docgen:end

func run(args []string, pitfall string, getenv configulator.Getenv, readFile func(string) ([]byte, error), out io.Writer) error {
	cmd := newCommand(pitfall, getenv, readFile)
	cmd.SetArgs(args)
	cmd.SetOut(out)
	cmd.SetErr(out)
	return cmd.Execute()
}

func main() {
	if err := run(os.Args[1:], os.Getenv("MYAPP_PITFALL"), os.LookupEnv, os.ReadFile, os.Stdout); err != nil {
		fmt.Fprintln(os.Stdout, "myapp:", err)
	}
}
