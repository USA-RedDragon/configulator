// Trigger every error type that Load can return and match each with errors.As.
package main

//go:generate go tool configulator -type Config -flags pflag

import (
	"errors"
	"fmt"
	"io"
	iofs "io/fs"
	"os"
	"time"

	configulator "github.com/USA-RedDragon/configulator/v2"
	cpflag "github.com/USA-RedDragon/configulator/v2/flags/pflag"
	"github.com/pelletier/go-toml/v2"
	"github.com/spf13/pflag"
)

type Config struct {
	Token   string        `name:"token" required:"true" secret:"true" description:"API token"`
	Timeout time.Duration `name:"timeout" default:"30s" description:"request timeout"`
	HTTP    HTTP          `name:"http"`
}

type HTTP struct {
	Port uint16 `name:"port" short:"p" default:"8080" description:"listen port"`
}

func (c Config) Validate() error { return nil }

// scenario is one way to make Load fail.
type scenario struct {
	name     string
	env      map[string]string
	files    map[string]string
	dirs     []string
	file     configulator.FileOptions
	envOpts  configulator.EnvironmentVariableOptions
	existing func(*pflag.FlagSet)
	args     []string
	// is reports whether err holds the error type this scenario triggers.
	is func(error) bool
}

func as[T error](err error) bool {
	var target T
	return errors.As(err, &target)
}

var token = map[string]string{"MYAPP_TOKEN": "t"}

// docgen:region scenarios
var scenarios = []scenario{
	{
		name: "ParseError from an env var",
		env:  map[string]string{"MYAPP_TOKEN": "t", "MYAPP_HTTP_PORT": "eighty"},
		is:   as[*configulator.ParseError],
	},
	{
		name:  "ParseError from a JSON file",
		env:   token,
		files: map[string]string{"config.json": `{"http": {"port": "eighty"}}`},
		is:    as[*configulator.ParseError],
	},
	{
		name:  "DecodeError from malformed JSON",
		env:   token,
		files: map[string]string{"config.json": `{"http": `},
		is:    as[*configulator.DecodeError],
	},
	{
		name:  "UnknownKeyError from a misspelled key",
		env:   token,
		files: map[string]string{"config.json": `{"http": {"prot": 9000}}`},
		is:    as[*configulator.UnknownKeyError],
	},
	{
		name:  "OpaqueSpellingError from a TOML table where a string belongs",
		env:   token,
		files: map[string]string{"config.toml": "[timeout]\nseconds = 30\n"},
		file: configulator.FileOptions{
			Search:   []string{"config.toml"},
			Decoders: configulator.Decoders{".toml": toml.Unmarshal},
		},
		is: as[*configulator.OpaqueSpellingError],
	},
	{
		name: "MissingFileError from an explicit file",
		env:  token,
		file: configulator.FileOptions{Explicit: "missing.json", Search: []string{"config.json"}},
		is:   as[*configulator.MissingFileError],
	},
	{
		name: "SearchPathError from a directory",
		env:  token,
		dirs: []string{"config.json"},
		is:   as[*configulator.SearchPathError],
	},
	{
		name: "NoFileFoundError with RequireFound",
		env:  token,
		file: configulator.FileOptions{Search: []string{"config.json"}, RequireFound: true},
		is:   as[*configulator.NoFileFoundError],
	},
	{
		name: "RequiredError from an unset field",
		is:   as[*configulator.RequiredError],
	},
	{
		name:    "BadEnvOptionsError from a lowercase prefix",
		env:     token,
		envOpts: configulator.EnvironmentVariableOptions{Prefix: "myapp_"},
		is:      as[*configulator.BadEnvOptionsError],
	},
	{
		name:     "FlagConflictError from a taken flag name",
		env:      token,
		existing: func(f *pflag.FlagSet) { f.String("http.port", "", "already here") },
		is:       as[*configulator.FlagConflictError],
	},
	{
		name:     "FlagConflictError from a taken shorthand",
		env:      token,
		existing: func(f *pflag.FlagSet) { f.BoolP("verbose", "p", false, "already here") },
		is:       as[*configulator.FlagConflictError],
	},
}

// docgen:end

func (s scenario) load() error {
	fs := pflag.NewFlagSet("myapp", pflag.ContinueOnError)
	if s.existing != nil {
		s.existing(fs)
	}
	getenv := func(k string) (string, bool) { v, ok := s.env[k]; return v, ok }
	readFile := func(p string) ([]byte, error) {
		for _, d := range s.dirs {
			if d == p {
				return nil, &iofs.PathError{Op: "read", Path: p, Err: errors.New("is a directory")}
			}
		}
		if v, ok := s.files[p]; ok {
			return []byte(v), nil
		}
		return nil, &iofs.PathError{Op: "open", Path: p, Err: iofs.ErrNotExist}
	}

	opts := s.file
	if opts.Search == nil && opts.Explicit == "" && !opts.RequireFound {
		opts.Search = []string{"config.json"}
	}
	envOpts := s.envOpts
	if envOpts.Prefix == "" {
		envOpts.Prefix = "MYAPP_"
	}

	c := configulator.New(ConfigSchema()).
		WithEnvironmentVariables(&envOpts).
		WithFile(&opts).
		WithEnviron(getenv).
		WithReadFile(readFile)
	cpflag.Bind(c, fs, ConfigPFlagHooks(), nil)
	if err := fs.Parse(s.args); err != nil {
		return err
	}
	_, err := c.Load()
	return err
}

func run(out io.Writer) error {
	for _, s := range scenarios {
		err := s.load()
		if err == nil {
			return fmt.Errorf("%s: Load returned no error", s.name)
		}
		fmt.Fprintf(out, "%s\n  %v\n  %T, errors.As matches: %t\n", s.name, err, err, s.is(err))
	}
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stdout, "error:", err)
	}
}
