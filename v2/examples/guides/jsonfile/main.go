// Load a config from defaults and a JSON file, with strict or lenient decoding.
package main

//go:generate go tool configulator -type Config -flags pflag

import (
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	configulator "github.com/USA-RedDragon/configulator/v2"
	"github.com/USA-RedDragon/configulator/v2/decoders/jsonv2"
	cpflag "github.com/USA-RedDragon/configulator/v2/flags/pflag"
	"github.com/spf13/pflag"
)

type Config struct {
	Timeout time.Duration `name:"timeout" default:"30s" description:"request timeout"`
	HTTP    HTTP          `name:"http"`
}

type HTTP struct {
	Host string `name:"host" default:"localhost" description:"listen address"`
	Port uint16 `name:"port" default:"8080" description:"listen port"`
}

func (c Config) Validate() error { return nil }

// docgen:region run
func run(args []string, getenv configulator.Getenv, out io.Writer) error {
	fs := pflag.NewFlagSet("jsonfile", pflag.ContinueOnError)
	lenient := fs.Bool("lenient", false, "ignore unknown keys in the JSON file")

	opts := &configulator.FileOptions{Search: []string{"config.json"}}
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
	if *lenient {
		opts.Decoders = configulator.Decoders{".json": jsonv2.Lenient}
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
