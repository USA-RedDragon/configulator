// The config of a small web service, from defaults, a YAML file, environment variables and flags.
package main

// docgen:region generate
//go:generate go tool configulator -type Config
//go:generate go tool configulator -type Config -markdown -markdown-file README.md -env-prefix MYAPP_
//go:generate go tool configulator -type Config -sample -sample-file config.example.yaml
// docgen:end

import (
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
	LogLevel string        `name:"log-level" default:"info" description:"log level: debug, info, warn or error"`
	Timeout  time.Duration `name:"timeout" default:"30s" description:"request timeout"`
	HTTP     HTTP          `name:"http"`
	DB       DB            `name:"db"`
}

type HTTP struct {
	Host string `name:"host" default:"localhost" description:"listen address"`
	Port uint16 `name:"port" short:"p" default:"8080" description:"listen port"`
}

type DB struct {
	URL string `name:"url" required:"true" secret:"true" description:"database URL"`
}

func (c Config) Validate() error { return nil }

func run(args []string, getenv configulator.Getenv, out io.Writer) error {
	fs := pflag.NewFlagSet("firstconfig", pflag.ContinueOnError)
	c := configulator.New(ConfigSchema()).
		WithEnvironmentVariables(&configulator.EnvironmentVariableOptions{Prefix: "MYAPP_", Separator: "_"}).
		WithFile(&configulator.FileOptions{
			Search:   []string{"config.yaml"},
			Decoders: configulator.Decoders{".yaml": yaml.Unmarshal},
		}).
		WithEnviron(getenv)
	cpflag.Bind(c, fs, ConfigPFlagHooks(), nil)
	if err := fs.Parse(args); err != nil {
		return err
	}
	cfg, err := c.Load()
	if err != nil {
		return err
	}
	fmt.Fprint(out, cfg.PrintConfig())
	rep := c.Report()
	for _, p := range rep.Paths() {
		o, _ := rep.Origin(p)
		fmt.Fprintf(out, "%-10s %-8s %s\n", p, o.Layer, o.Detail)
	}
	return nil
}

func main() {
	if err := run(os.Args[1:], os.LookupEnv, os.Stdout); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
