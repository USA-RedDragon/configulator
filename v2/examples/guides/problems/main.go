// Trigger the load errors that people ask about, one scenario for each argument.
package main

//go:generate go tool configulator -type Config

import (
	"fmt"
	"io"
	"os"

	configulator "github.com/USA-RedDragon/configulator/v2"
	cpflag "github.com/USA-RedDragon/configulator/v2/flags/pflag"
	"github.com/spf13/pflag"
)

type Config struct {
	HTTP HTTP `name:"http"`
}

type HTTP struct {
	Host string `name:"host" default:"localhost" description:"listen address"`
	Port uint16 `name:"port" default:"8080" description:"listen port"`
}

func (c Config) Validate() error { return nil }

func load(scenario string, getenv configulator.Getenv) error {
	fs := pflag.NewFlagSet("problems", pflag.ContinueOnError)
	c := configulator.New(ConfigSchema()).
		WithEnvironmentVariables(&configulator.EnvironmentVariableOptions{Prefix: "MYAPP_", Separator: "_"}).
		WithEnviron(getenv)
	switch scenario {
	case "flag-conflict":
		fs.String("http.port", "", "a flag that the app already registered")
		c.WithFile(&configulator.FileOptions{Search: []string{"config.json"}})
	case "unknown-key":
		c.WithFile(&configulator.FileOptions{Search: []string{"unknown-key.json"}})
	case "missing-file":
		c.WithFile(&configulator.FileOptions{Explicit: "absent.json"})
	case "no-file":
		c.WithFile(&configulator.FileOptions{Search: []string{"absent.json"}, RequireFound: true})
	case "bad-env":
	default:
		return fmt.Errorf("unknown scenario %q", scenario)
	}
	cpflag.Bind(c, fs, ConfigPFlagHooks(), nil)
	_, err := c.Load()
	return err
}

func run(args []string, getenv configulator.Getenv, out io.Writer) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: problems SCENARIO")
	}
	if err := load(args[0], getenv); err != nil {
		fmt.Fprintf(out, "%T\n%v\n", err, err)
	}
	return nil
}

func main() {
	if err := run(os.Args[1:], os.LookupEnv, os.Stdout); err != nil {
		fmt.Println(err)
		os.Exit(2)
	}
}
