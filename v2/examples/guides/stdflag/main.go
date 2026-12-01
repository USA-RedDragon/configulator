// Bind a config to a standard library flag.FlagSet with -flags std.
package main

//go:generate go tool configulator -type Config -flags std

import (
	"flag"
	"fmt"
	"io"
	"os"

	configulator "github.com/USA-RedDragon/configulator/v2"
	cstd "github.com/USA-RedDragon/configulator/v2/flags/std"
)

type Config struct {
	Debug  bool   `name:"debug" default:"true" description:"verbose output"`
	Listen string `name:"listen" default:":8080" description:"listen address"`
	HTTP   HTTP   `name:"http"`
}

type HTTP struct {
	Port uint16 `name:"port" default:"8080" description:"listen port"`
}

func (c Config) Validate() error { return nil }

// docgen:region run
func run(args []string, getenv configulator.Getenv, out io.Writer) error {
	fs := flag.NewFlagSet("myapp", flag.ContinueOnError)
	fs.SetOutput(out)

	c := configulator.New(ConfigSchema()).
		WithEnvironmentVariables(&configulator.EnvironmentVariableOptions{Prefix: "MYAPP_"}).
		WithFile(&configulator.FileOptions{Search: []string{"config.json"}}).
		WithEnviron(getenv)
	cstd.Bind(c, fs, ConfigStdFlagHooks(), nil)

	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("unexpected arguments %q", fs.Args())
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
		fmt.Fprintln(os.Stdout, "myapp:", err)
	}
}
