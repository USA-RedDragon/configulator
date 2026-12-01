// Mark config fields as secrets so they stay out of logs, errors, docs and help.
package main

//go:generate go tool configulator -type Config -flags pflag

import (
	"errors"
	"fmt"
	"io"
	"os"

	configulator "github.com/USA-RedDragon/configulator/v2"
	cpflag "github.com/USA-RedDragon/configulator/v2/flags/pflag"
	"github.com/spf13/pflag"
)

type Config struct {
	LogLevel string `name:"log-level" default:"info" description:"log level"`
	DB       DB     `name:"db"`
	API      API    `name:"api"`
}

type DB struct {
	Host     string `name:"host" default:"db.example.com" description:"database host"`
	Password string `name:"password" secret:"true" description:"database password"`
}

type API struct {
	Key string `name:"key" secret:"true" default:"dev-only-key" description:"API key"`
	PIN uint16 `name:"pin" secret:"true" description:"four digit PIN"`
}

func (c Config) Validate() error { return nil }

// docgen:region run
func run(args []string, getenv configulator.Getenv, out io.Writer) error {
	fs := pflag.NewFlagSet("secrets", pflag.ContinueOnError)
	fs.SetOutput(out)
	c := configulator.New(ConfigSchema()).
		WithEnviron(getenv).
		WithEnvironmentVariables(&configulator.EnvironmentVariableOptions{Prefix: "MYAPP_"})
	cpflag.Bind(c, fs, ConfigPFlagHooks(), nil)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, pflag.ErrHelp) {
			return nil
		}
		return err
	}
	cfg, err := c.Load()
	if err != nil {
		return err
	}
	fmt.Fprint(out, cfg.PrintConfig())
	fmt.Fprintf(out, "key length: %d\n", len(cfg.API.Key))
	return nil
}

// docgen:end

func main() {
	if err := run(os.Args[1:], os.LookupEnv, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
