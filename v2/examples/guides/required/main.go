// Fail at load time when a required setting is missing.
package main

//go:generate go tool configulator -type Config -flags pflag

import (
	"errors"
	"fmt"
	"io"
	"os"

	configulator "github.com/USA-RedDragon/configulator/v2"
	cpflag "github.com/USA-RedDragon/configulator/v2/flags/pflag"
	"github.com/goccy/go-yaml"
	"github.com/spf13/pflag"
)

type Config struct {
	Region string `name:"region" required:"true" description:"cloud region"`
	DB     DB     `name:"db"`
	Cache  *Cache `name:"cache"`
}

type DB struct {
	URL  string `name:"url" required:"true" description:"database URL"`
	Pool uint16 `name:"pool" default:"10" description:"connection pool size"`
}

type Cache struct {
	Addr string `name:"addr" required:"true" description:"cache address"`
	TTL  string `name:"ttl" default:"5m" description:"entry lifetime"`
}

func (c Config) Validate() error { return nil }

// docgen:region run
func run(args []string, getenv configulator.Getenv, out io.Writer) error {
	fs := pflag.NewFlagSet("required", pflag.ContinueOnError)
	c := configulator.New(ConfigSchema()).
		WithEnviron(getenv).
		WithEnvironmentVariables(&configulator.EnvironmentVariableOptions{Prefix: "MYAPP_"}).
		WithFile(&configulator.FileOptions{
			Search:   []string{"config.yaml"},
			Decoders: configulator.Decoders{".yaml": yaml.Unmarshal},
		})
	cpflag.Bind(c, fs, ConfigPFlagHooks(), nil)
	if err := fs.Parse(args); err != nil {
		return err
	}
	cfg, err := c.Load()
	var missing *configulator.RequiredError
	if errors.As(err, &missing) {
		fmt.Fprintf(out, "missing setting: %s\n", missing.Path)
		return nil
	}
	if err != nil {
		return err
	}
	_, err = fmt.Fprint(out, cfg.PrintConfig())
	return err
}

// docgen:end

func main() {
	if err := run(os.Args[1:], os.LookupEnv, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
