# Package configulator

The package at `github.com/USA-RedDragon/configulator/v2`. The same text is on [pkg.go.dev](https://pkg.go.dev/github.com/USA-RedDragon/configulator/v2), where each exported name has its own entry.

<!-- docgen:doc pkg=. -->
Package configulator loads a config struct from defaults, a config file, environment variables and command-line flags. Each layer overrides the one before it.

There is no reflection at run time. The configulator command reads your struct and writes the loading code next to it.

### Getting started

Install the library and the generator:

	go get github.com/USA-RedDragon/configulator/v2
	go get -tool github.com/USA-RedDragon/configulator/v2/cmd/configulator

Write the config struct, with a go:generate line and a Validate method:

	//go:generate go tool configulator -type Config

	type Config struct {
		LogLevel string   `name:"log-level" default:"info" description:"log level"`
		HTTP     Listener `name:"http"`
	}

	type Listener struct {
		Host string `name:"host" default:"localhost" description:"listen address"`
		Port uint16 `name:"port" default:"8080" description:"listen port"`
	}

	func (c Config) Validate() error { return nil }

Run go generate. It writes config\_configulator.go, which has ConfigSchema and ConfigPFlagHooks. Then load the config:

	c := configulator.New(ConfigSchema()).
		WithEnvironmentVariables(&configulator.EnvironmentVariableOptions{Prefix: "MYAPP_", Separator: "_"}).
		WithFile(&configulator.FileOptions{
			Search:   []string{"config.yaml"},
			Decoders: configulator.Decoders{".yaml": yaml.Unmarshal},
		})
	cpflag.Bind(c, pflag.CommandLine, ConfigPFlagHooks(), nil)
	pflag.Parse()
	cfg, err := c.Load()

Now http.port can be set in config.yaml, with MYAPP\_HTTP\_PORT=9000, or with --http.port=9000. --config picks a different file.

### Struct tags

  - name:"key" is the key in files, env and flags. It falls back to the json or yaml tag.
  - default:"value" is the default. The generator checks it, except on a type with its own UnmarshalText, which Load parses instead.
  - description:"text" is the flag help and the description in generated docs.
  - env:"NAME" and flag:"name" rename this field's part of the env var or flag name. "-" skips that layer.
  - short:"p" is a pflag shorthand.
  - required:"true" makes Load fail if no layer sets the field.
  - secret:"true" hides the value in PrintConfig, errors, generated docs and flag help.
  - opaque:"true" decodes the field with its UnmarshalText method.

### Flags

The flags/pflag package binds the config to a spf13/pflag FlagSet, and flags/std binds it to a standard library flag.FlagSet. Pick one with the generator's -flags option. With -flags none there are no flags. Cobra's shell completion works for the pflag flags, and --config completes files with the extensions in FileOptions.Decoders.

A bool flag takes a value only after =: --debug sets true and --debug=false sets false. In --debug false, false is the next argument.

With cobra subcommands, bind the root command's PersistentFlags(). The config flags and --config then work before or after any subcommand and show under Global Flags in its help, while each subcommand keeps its own flags and arguments. Bound to Flags(), they work on the root command only.

### Errors

Load returns these error types, which errors.As can match: ParseError, DecodeError, UnknownKeyError, OpaqueSpellingError, MissingFileError, SearchPathError, NoFileFoundError, RequiredError, BadEnvOptionsError and FlagConflictError. An error from Validate is returned as it is. A bad value in a JSON file is a ParseError inside the DecodeError, with the full dotted path of the field.

### Generated docs

The generator can also print a JSON Schema (-schema), a sample config file (-sample) or a Markdown table of every option (-markdown). See the README for keeping a README table and config.example.yaml up to date.
<!-- /docgen:doc -->

## Configulator

<!-- docgen:doc pkg=. name=Configulator -->
Configulator loads a config of type C from defaults, a config file, environment variables and flags, in increasing order of precedence.
<!-- /docgen:doc -->

### New

<!-- docgen:doc pkg=. name=New -->
New creates a Configulator from a generated Schema (ConfigSchema()).
<!-- /docgen:doc -->

### FromContext

<!-- docgen:doc pkg=. name=FromContext -->
FromContext retrieves a Configulator stored by WithContext.
<!-- /docgen:doc -->

### Load

<!-- docgen:doc pkg=. name=Configulator.Load -->
Load reads the configuration from defaults, files, environment variables and flags, then calls Validate if C implements Validator. On error it returns the config as loaded so far, without the layer that failed.
<!-- /docgen:doc -->

### LoadWithoutValidation

<!-- docgen:doc pkg=. name=Configulator.LoadWithoutValidation -->
LoadWithoutValidation is Load without the Validator step.
<!-- /docgen:doc -->

### Default

<!-- docgen:doc pkg=. name=Configulator.Default -->
Default returns the configuration with only the defaults layer applied.
<!-- /docgen:doc -->

### Report

<!-- docgen:doc pkg=. name=Configulator.Report -->
Report returns the origin report. Before Load it is empty, never nil.
<!-- /docgen:doc -->

### WithFile

<!-- docgen:doc pkg=. name=Configulator.WithFile -->
WithFile enables the file layer.
<!-- /docgen:doc -->

### WithEnvironmentVariables

<!-- docgen:doc pkg=. name=Configulator.WithEnvironmentVariables -->
WithEnvironmentVariables enables the env layer. A nil opts means no prefix and separator "\_".
<!-- /docgen:doc -->

### WithArraySeparator

<!-- docgen:doc pkg=. name=Configulator.WithArraySeparator -->
WithArraySeparator sets the list separator for env vars and list defaults, including defaults inside list and map elements. The default is ",". Flags always split lists on ",".
<!-- /docgen:doc -->

### WithContext

<!-- docgen:doc pkg=. name=Configulator.WithContext -->
WithContext stores the Configulator in a context.
<!-- /docgen:doc -->

### WithEnviron

<!-- docgen:doc pkg=. name=Configulator.WithEnviron -->
WithEnviron injects an environment lookup for tests.
<!-- /docgen:doc -->

### WithReadFile

<!-- docgen:doc pkg=. name=Configulator.WithReadFile -->
WithReadFile injects a file reader for tests.
<!-- /docgen:doc -->

## Options

### FileOptions

<!-- docgen:doc pkg=. name=FileOptions -->
FileOptions configures the file layer.
<!-- /docgen:doc -->

<!-- docgen:code file=v2/options.go symbol=FileOptions -->
```go
type FileOptions struct {
	// Search paths are tried in order and the first readable file wins.
	// Missing paths are skipped; a directory or unreadable path is a
	// SearchPathError.
	Search []string
	// Explicit, if set, must exist and be readable (MissingFileError
	// otherwise), and Search is ignored. --config works the same way.
	Explicit string
	// RequireFound returns NoFileFoundError when no search path matched.
	RequireFound bool
	// Decoders picks the decoder by file extension. See Decoders.
	Decoders Decoders
	// FlagName is the config-file flag name; "" means "config".
	FlagName string
	// Shorthand is the config-file flag shorthand; "" means "c" with the
	// pflag adapter. Setting it with the stdlib flag adapter is an error.
	Shorthand string
}
```
<!-- /docgen:code -->

### EnvironmentVariableOptions

<!-- docgen:doc pkg=. name=EnvironmentVariableOptions -->
EnvironmentVariableOptions configures the env layer.
<!-- /docgen:doc -->

<!-- docgen:code file=v2/options.go symbol=EnvironmentVariableOptions -->
```go
type EnvironmentVariableOptions struct {
	// Prefix is prepended as-is to every variable name and must be
	// uppercase.
	Prefix string
	// Separator joins nested levels and must not contain "-". Empty
	// means "_".
	Separator string
}
```
<!-- /docgen:code -->

### Decoders

<!-- docgen:doc pkg=. name=Decoders -->
Decoders maps lowercase file extensions (with the dot) to decoders. Register both ".yml" and ".yaml" if you want both. A nil Decoders means strict encoding/json/v2 for ".json" and an error for anything else.
<!-- /docgen:doc -->

### StrictJSON

<!-- docgen:doc pkg=. name=StrictJSON -->
StrictJSON is the default decoder. It rejects unknown members.
<!-- /docgen:doc -->

## Validation

<!-- docgen:doc pkg=. name=Validator -->
Validator is called by Load when the config type implements it.
<!-- /docgen:doc -->

## Reports

### Report

<!-- docgen:doc pkg=. name=Report -->
Report maps dotted field paths (tag names joined by ".", list indices as "\[i]", map keys quoted if they contain "." or "\[") to where each value came from. Fields with no default that no layer set have no entry.
<!-- /docgen:doc -->

### Origin

<!-- docgen:doc pkg=. name=Origin -->
Origin records where a field's value came from. Detail is the file path, environment variable name, or flag name.
<!-- /docgen:doc -->

### Layer

<!-- docgen:doc pkg=. name=Layer -->
Layer identifies which configuration source supplied a value.
<!-- /docgen:doc -->

## Errors

<!-- docgen:errors pkg=. type=Configulator -->
The doc comments of [`Configulator`](https://pkg.go.dev/github.com/USA-RedDragon/configulator/v2#Configulator) and its methods name no error.
<!-- /docgen:errors -->

## Generated code

### Schema

<!-- docgen:doc pkg=. name=Schema -->
Schema is filled in by generated code (ConfigSchema()).
<!-- /docgen:doc -->
