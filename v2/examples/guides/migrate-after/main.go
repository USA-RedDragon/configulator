// The same loader as migrate-before, written with configulator.
package main

//go:generate go tool configulator -type Config -flags std

import (
	"flag"
	"fmt"
	"io"
	"os"

	configulator "github.com/USA-RedDragon/configulator/v2"
	cstd "github.com/USA-RedDragon/configulator/v2/flags/std"
	"github.com/goccy/go-yaml"
)

type Config struct {
	LogLevel string `name:"log-level" default:"info" description:"log level"`
	HTTP     HTTP   `name:"http"`
	Workers  int    `name:"workers" default:"4" description:"worker count"`
	Metrics  bool   `name:"metrics" default:"true" description:"serve metrics"`
}

type HTTP struct {
	Host string `name:"host" default:"localhost" description:"listen address"`
	Port uint16 `name:"port" default:"8080" description:"listen port"`
}

func (c Config) Validate() error { return nil }

// docgen:region load
func load(args []string, getenv configulator.Getenv, readFile func(string) ([]byte, error)) (*Config, error) {
	files := &configulator.FileOptions{
		Search:   []string{"config.yaml"},
		Decoders: configulator.Decoders{".yaml": yaml.Unmarshal, ".yml": yaml.Unmarshal},
	}
	if path, ok := getenv("MYAPP_CONFIG"); ok && path != "" {
		files.Explicit = path
	}
	c := configulator.New(ConfigSchema()).
		WithEnvironmentVariables(&configulator.EnvironmentVariableOptions{Prefix: "MYAPP_", Separator: "__"}).
		WithFile(files).
		WithEnviron(getenv).
		WithReadFile(readFile)

	fs := flag.NewFlagSet("myapp", flag.ContinueOnError)
	cstd.Bind(c, fs, ConfigStdFlagHooks(), nil)
	if err := fs.Parse(args); err != nil {
		return nil, err
	}
	return c.Load()
}

// docgen:end

func run(args []string, getenv configulator.Getenv, readFile func(string) ([]byte, error), out io.Writer) error {
	cfg, err := load(args, getenv, readFile)
	if err != nil {
		return err
	}
	_, err = fmt.Fprint(out, cfg.PrintConfig())
	return err
}

func main() {
	if err := run(os.Args[1:], os.LookupEnv, os.ReadFile, os.Stdout); err != nil {
		fmt.Fprintln(os.Stdout, err)
		os.Exit(1)
	}
}
