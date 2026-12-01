# Package flags/std

The package at `github.com/USA-RedDragon/configulator/v2/flags/std` binds a config to a standard library `flag.FlagSet`. The generator writes the hooks that it takes when run with `-flags std`. See [pkg.go.dev](https://pkg.go.dev/github.com/USA-RedDragon/configulator/v2/flags/std).

<!-- docgen:doc pkg=flags/std -->
Package std binds a generated configulator schema to a stdlib flag.FlagSet. The stdlib flag package has no shorthands, slice types or repeated flags, and the generated -flags=std code handles that.
<!-- /docgen:doc -->

## Bind

<!-- docgen:doc pkg=flags/std name=Bind -->
Bind adds the config flags to fs and applies them at Load.
<!-- /docgen:doc -->

## Options

<!-- docgen:doc pkg=flags/std name=Options -->
Options configures flag naming.
<!-- /docgen:doc -->

<!-- docgen:code file=v2/flags/std/bind.go symbol=Options -->
```go
type Options struct {
	// Separator joins nested levels in flag names. Default "." (-http.port).
	Separator string
}
```
<!-- /docgen:code -->

## Hooks

<!-- docgen:doc pkg=flags/std name=Hooks -->
Hooks is provided by generated code (-flags=std).
<!-- /docgen:doc -->

<!-- docgen:code file=v2/flags/std/bind.go symbol=Hooks -->
```go
type Hooks[C any] struct {
	// Register adds every config flag to fs. It returns a
	// *configulator.FlagConflictError on a duplicate name, since flag
	// would panic.
	Register func(fs *flag.FlagSet, o *Options) error
	// Apply copies the set flags onto the config. isSet holds the names
	// that were set on the command line (from flag.Visit). sep is the list
	// separator for the defaults of an optional struct a flag allocates.
	Apply func(cfg *C, fs *flag.FlagSet, o *Options, isSet map[string]bool, sep string, set configulator.SetOrigin) error
}
```
<!-- /docgen:code -->

## Example

<!-- docgen:code file=v2/examples/stdflag/main.go -->
```go
// Stdlib flag instead of cobra/pflag, using -flags std.
package main

//go:generate go tool configulator -type Config -flags std

import (
	"flag"
	"fmt"
	"os"

	configulator "github.com/USA-RedDragon/configulator/v2"
	cstd "github.com/USA-RedDragon/configulator/v2/flags/std"
)

type Config struct {
	Listen string `name:"listen" default:":8080" description:"listen address"`
	Debug  bool   `name:"debug" description:"debug mode"`
}

func (c Config) Validate() error { return nil }

func main() {
	fs := flag.NewFlagSet("stdflag", flag.ExitOnError)
	c := configulator.New(ConfigSchema()).
		WithFile(&configulator.FileOptions{Search: []string{"config.json"}}).
		WithEnvironmentVariables(&configulator.EnvironmentVariableOptions{Prefix: "APP_"})
	cstd.Bind(c, fs, ConfigStdFlagHooks(), nil)
	_ = fs.Parse(os.Args[1:])

	cfg, err := c.Load()
	if err != nil {
		panic(err)
	}
	fmt.Printf("listen=%s debug=%v\n", cfg.Listen, cfg.Debug)
}
```
<!-- /docgen:code -->
