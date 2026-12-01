// Read config values from environment variables.
package main

//go:generate go tool configulator -type Config -flags none

import (
	"flag"
	"fmt"
	"io"
	"os"

	configulator "github.com/USA-RedDragon/configulator/v2"
)

type Config struct {
	LogLevel string   `name:"log-level" default:"info" description:"log level"`
	Debug    bool     `name:"debug" description:"enable debug output"`
	Tags     []string `name:"tags" description:"labels added to every record"`
	HTTP     HTTP     `name:"http"`
	Cache    Cache    `name:"cache" env:"CACHE_SERVER"`
	Scratch  string   `name:"scratch-dir" env:"-" default:"/tmp/myapp" description:"scratch directory, never read from the environment"`
}

type HTTP struct {
	Host string `name:"host" default:"localhost" description:"listen address"`
	Port uint16 `name:"listen-port" default:"8080" description:"listen port"`
}

type Cache struct {
	Addr string `name:"addr" default:"cache.example.com:6379" description:"cache address"`
}

func (c Config) Validate() error { return nil }

// docgen:region run
func run(args []string, getenv configulator.Getenv, out io.Writer) error {
	fs := flag.NewFlagSet("envvars", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	prefix := fs.String("prefix", "MYAPP_", "environment variable prefix")
	separator := fs.String("separator", "_", "environment variable separator")
	if err := fs.Parse(args); err != nil {
		return err
	}

	cfg, err := configulator.New(ConfigSchema()).
		WithEnviron(getenv).
		WithEnvironmentVariables(&configulator.EnvironmentVariableOptions{
			Prefix:    *prefix,
			Separator: *separator,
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
