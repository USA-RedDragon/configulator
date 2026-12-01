// Load a config from defaults and a YAML file, named by --config or found on a search path.
package main

//go:generate go tool configulator -type Config -flags pflag

import (
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	configulator "github.com/USA-RedDragon/configulator/v2"
	cpflag "github.com/USA-RedDragon/configulator/v2/flags/pflag"
	"github.com/goccy/go-yaml"
	"github.com/spf13/pflag"
)

type Config struct {
	LogLevel string        `name:"log-level" default:"info" description:"log level"`
	Timeout  time.Duration `name:"timeout" default:"30s" description:"request timeout"`
	HTTP     HTTP          `name:"http"`
}

type HTTP struct {
	Host string `name:"host" default:"localhost" description:"listen address"`
	Port uint16 `name:"port" default:"8080" description:"listen port"`
}

func (c Config) Validate() error { return nil }

// docgen:region run
func run(args []string, getenv configulator.Getenv, out io.Writer) error {
	fs := pflag.NewFlagSet("fileyaml", pflag.ContinueOnError)
	c := configulator.New(ConfigSchema()).
		WithEnviron(getenv).
		WithFile(&configulator.FileOptions{
			Search:   []string{"config.yaml", "/etc/myapp/config.yaml"},
			Decoders: configulator.Decoders{".yaml": yaml.Unmarshal, ".yml": yaml.Unmarshal},
		}).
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
	if file := c.Report().File(); file.Path != "" {
		fmt.Fprintf(out, "file: %s\n", file.Path)
	}
	return nil
}

// docgen:end

func main() {
	if err := run(os.Args[1:], os.LookupEnv, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
