// A config type whose README table and example config come from go generate.
package main

// docgen:region generate
//go:generate go tool configulator -type Config -flags std
//go:generate go tool configulator -type Config -markdown -markdown-file README.md -env-prefix MYAPP_
//go:generate go tool configulator -type Config -sample -sample-file config.example.yaml
// docgen:end

import (
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	configulator "github.com/USA-RedDragon/configulator/v2"
	cstd "github.com/USA-RedDragon/configulator/v2/flags/std"
	"github.com/goccy/go-yaml"
)

type Config struct {
	LogLevel string        `name:"log-level" default:"info" description:"log level: debug, info, warn or error"`
	Timeout  time.Duration `name:"timeout" default:"30s" description:"request timeout"`
	HTTP     HTTP          `name:"http"`
	DB       DB            `name:"db"`
	Admins   []string      `name:"admins" default:"alice,bob" description:"users with admin rights"`
}

type HTTP struct {
	Host string `name:"host" default:"localhost" description:"listen address"`
	Port uint16 `name:"port" default:"8080" description:"listen port"`
}

type DB struct {
	URL string `name:"url" required:"true" secret:"true" description:"database URL"`
}

func (c Config) Validate() error { return nil }

func run(args []string, getenv configulator.Getenv, out io.Writer) error {
	c := configulator.New(ConfigSchema()).
		WithEnvironmentVariables(&configulator.EnvironmentVariableOptions{Prefix: "MYAPP_"}).
		WithFile(&configulator.FileOptions{
			Search:   []string{"config.yaml"},
			Decoders: configulator.Decoders{".yaml": yaml.Unmarshal},
		}).
		WithEnviron(getenv)

	fs := flag.NewFlagSet("myapp", flag.ContinueOnError)
	cstd.Bind(c, fs, ConfigStdFlagHooks(), nil)
	if err := fs.Parse(args); err != nil {
		return err
	}
	cfg, err := c.Load()
	if err != nil {
		return err
	}
	_, err = fmt.Fprint(out, cfg.PrintConfig())
	return err
}

func main() {
	if err := run(os.Args[1:], os.LookupEnv, os.Stdout); err != nil {
		fmt.Fprintln(os.Stdout, err)
		os.Exit(1)
	}
}
