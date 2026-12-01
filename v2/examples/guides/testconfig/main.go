// Load a config through injected environment and file readers, so tests need no real files or variables.
package main

//go:generate go tool configulator -type Config -flags none

import (
	"fmt"
	"io"
	"os"

	configulator "github.com/USA-RedDragon/configulator/v2"
	"github.com/goccy/go-yaml"
)

type Config struct {
	LogLevel string `name:"log-level" default:"info" description:"log level"`
	HTTP     HTTP   `name:"http"`
	DB       DB     `name:"db"`
}

type HTTP struct {
	Host string `name:"host" default:"localhost" description:"listen address"`
	Port uint16 `name:"port" default:"8080" description:"listen port"`
}

type DB struct {
	URL string `name:"url" required:"true" secret:"true" description:"database URL"`
}

func (c Config) Validate() error { return nil }

// docgen:region configure
func configure(getenv configulator.Getenv, readFile func(string) ([]byte, error)) *configulator.Configulator[Config] {
	return configulator.New(ConfigSchema()).
		WithEnvironmentVariables(&configulator.EnvironmentVariableOptions{Prefix: "MYAPP_", Separator: "_"}).
		WithFile(&configulator.FileOptions{
			Search:   []string{"config.yaml"},
			Decoders: configulator.Decoders{".yaml": yaml.Unmarshal},
		}).
		WithEnviron(getenv).
		WithReadFile(readFile)
}

// docgen:end

func run(getenv configulator.Getenv, readFile func(string) ([]byte, error), out io.Writer) error {
	cfg, err := configure(getenv, readFile).Load()
	if err != nil {
		return err
	}
	_, err = fmt.Fprint(out, cfg.PrintConfig())
	return err
}

func main() {
	if err := run(os.LookupEnv, os.ReadFile, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
