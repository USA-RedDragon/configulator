// Print where each config value came from with Report.
package main

//go:generate go tool configulator -type Config -flags pflag

import (
	"fmt"
	"io"
	"os"

	configulator "github.com/USA-RedDragon/configulator/v2"
	cpflag "github.com/USA-RedDragon/configulator/v2/flags/pflag"
	"github.com/goccy/go-yaml"
	"github.com/spf13/pflag"
)

type Config struct {
	LogLevel string          `name:"log-level" default:"info" description:"log level"`
	HTTP     HTTP            `name:"http"`
	Token    string          `name:"token" secret:"true" description:"API token"`
	Hosts    []string        `name:"hosts" description:"allowed hosts"`
	Peers    []Peer          `name:"peers" description:"upstream peers"`
	Pools    map[string]Pool `name:"pools" description:"worker pools"`
}

type HTTP struct {
	Host string `name:"host" default:"localhost" description:"listen address"`
	Port uint16 `name:"port" default:"8080" description:"listen port"`
}

type Peer struct {
	Name  string `name:"name" description:"peer name"`
	Slots int    `name:"slots" default:"2" description:"connection slots"`
}

type Pool struct {
	Size int `name:"size" default:"5" description:"worker count"`
}

func (c Config) Validate() error { return nil }

// docgen:region run
func run(args []string, getenv configulator.Getenv, readFile func(string) ([]byte, error), out io.Writer) error {
	fs := pflag.NewFlagSet("myapp", pflag.ContinueOnError)
	c := configulator.New(ConfigSchema()).
		WithEnvironmentVariables(&configulator.EnvironmentVariableOptions{Prefix: "MYAPP_"}).
		WithFile(&configulator.FileOptions{
			Search:   []string{"config.yaml"},
			Decoders: configulator.Decoders{".yaml": yaml.Unmarshal},
		}).
		WithEnviron(getenv).
		WithReadFile(readFile)
	cpflag.Bind(c, fs, ConfigPFlagHooks(), nil)
	if err := fs.Parse(args); err != nil {
		return err
	}
	if _, err := c.Load(); err != nil {
		return err
	}

	rep := c.Report()
	for _, path := range rep.Paths() {
		o, _ := rep.Origin(path)
		fmt.Fprintf(out, "%-22s %-8s %s\n", path, o.Layer, o.Detail)
	}
	if _, ok := rep.Origin("token"); !ok {
		fmt.Fprintln(out, "token has no origin")
	}

	f := rep.File()
	fmt.Fprintf(out, "file: path=%q how=%s searched=%v\n", f.Path, pathOrigin(f.Origin), f.Searched)
	return nil
}

// docgen:end

func pathOrigin(o configulator.FilePathOrigin) string {
	switch o {
	case configulator.PathSearch:
		return "search"
	case configulator.PathConfigFlag:
		return "config flag"
	case configulator.PathExplicit:
		return "explicit"
	}
	return "none"
}

func main() {
	if err := run(os.Args[1:], os.LookupEnv, os.ReadFile, os.Stdout); err != nil {
		fmt.Fprintln(os.Stdout, "myapp:", err)
	}
}
