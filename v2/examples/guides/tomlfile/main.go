// Load a config from defaults and a TOML file, with strict or lenient decoding.
package main

//go:generate go tool configulator -type Config -flags pflag

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	configulator "github.com/USA-RedDragon/configulator/v2"
	cpflag "github.com/USA-RedDragon/configulator/v2/flags/pflag"
	"github.com/pelletier/go-toml/v2"
	"github.com/spf13/pflag"
)

type Config struct {
	Timeout time.Duration `name:"timeout" default:"30s" description:"request timeout"`
	DB      DB            `name:"db"`
}

type DB struct {
	URL  string `name:"url" default:"postgres://localhost/app" description:"database URL"`
	Pool uint16 `name:"pool" default:"10" description:"connection pool size"`
}

func (c Config) Validate() error { return nil }

// docgen:region strict
func strictTOML(b []byte, v any) error {
	d := toml.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	return d.Decode(v)
}

// docgen:end

// docgen:region run
func run(args []string, getenv configulator.Getenv, out io.Writer) error {
	fs := pflag.NewFlagSet("tomlfile", pflag.ContinueOnError)
	strict := fs.Bool("strict", false, "reject unknown keys in the TOML file")

	opts := &configulator.FileOptions{
		Search:   []string{"config.toml"},
		Decoders: configulator.Decoders{".toml": toml.Unmarshal},
	}
	c := configulator.New(ConfigSchema()).
		WithEnviron(getenv).
		WithFile(opts)
	cpflag.Bind(c, fs, ConfigPFlagHooks(), nil)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, pflag.ErrHelp) {
			return nil
		}
		return err
	}
	if *strict {
		opts.Decoders[".toml"] = strictTOML
	}

	cfg, err := c.Load()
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
