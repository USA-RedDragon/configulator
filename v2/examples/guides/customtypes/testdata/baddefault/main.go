// Fails at load: a default that the UnmarshalText method of the type rejects.
package main

//go:generate go tool configulator -type Config -flags none

import (
	"fmt"
	"io"
	"os"
	"strings"

	"net/netip"

	configulator "github.com/USA-RedDragon/configulator/v2"
	"github.com/goccy/go-yaml"
)

// docgen:region level
type Level int

const (
	Debug Level = iota
	Info
	Warn
	Error
)

var levelNames = []string{"debug", "info", "warn", "error"}

func (l Level) String() string { return levelNames[l] }

func (l *Level) UnmarshalText(text []byte) error {
	for i, name := range levelNames {
		if strings.EqualFold(string(text), name) {
			*l = Level(i)
			return nil
		}
	}
	return fmt.Errorf("unknown level %q, want one of %s", text, strings.Join(levelNames, ", "))
}

// docgen:end

// docgen:region config
type Config struct {
	Listen netip.Addr `name:"listen" default:"127.0.0.1" description:"address to listen on"`
	Level  Level      `name:"level" opaque:"true" default:"loud" description:"log level"`
}

// docgen:end

func (c Config) Validate() error { return nil }

// docgen:region run
func run(args []string, getenv configulator.Getenv, out io.Writer) error {
	search := []string{"config.yaml"}
	if len(args) > 0 {
		search = args
	}
	cfg, err := configulator.New(ConfigSchema()).
		WithEnviron(getenv).
		WithEnvironmentVariables(&configulator.EnvironmentVariableOptions{Prefix: "MYAPP_"}).
		WithFile(&configulator.FileOptions{
			Search:   search,
			Decoders: configulator.Decoders{".yaml": yaml.Unmarshal},
		}).
		Load()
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
