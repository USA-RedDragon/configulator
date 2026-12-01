# Package flags/pflag

The package at `github.com/USA-RedDragon/configulator/v2/flags/pflag` binds a config to a `spf13/pflag` flag set, such as the flags of a cobra command. The generator writes the hooks that it takes when run with `-flags pflag`, which is the default. See [pkg.go.dev](https://pkg.go.dev/github.com/USA-RedDragon/configulator/v2/flags/pflag).

## Bind

<!-- docgen:doc pkg=flags/pflag name=Bind -->
Bind adds the config flags to fs right away (cobra parses args before RunE) and applies them at Load. Call it after WithFile so --config gets the right default. --config is annotated the way cobra's MarkFlagFilename does it, so cobra's shell completion offers files with the extensions in FileOptions.Decoders.
<!-- /docgen:doc -->

## Options

<!-- docgen:doc pkg=flags/pflag name=Options -->
Options configures flag naming.
<!-- /docgen:doc -->

<!-- docgen:code file=v2/flags/pflag/bind.go symbol=Options -->
```go
type Options struct {
	// Separator joins nested levels in flag names. Default "." (--http.port).
	Separator string
}
```
<!-- /docgen:code -->

## Hooks

<!-- docgen:doc pkg=flags/pflag name=Hooks -->
Hooks is provided by generated code (-flags=pflag).
<!-- /docgen:doc -->

<!-- docgen:code file=v2/flags/pflag/bind.go symbol=Hooks -->
```go
type Hooks[C any] struct {
	// Register adds every config flag to fs. It returns a
	// *configulator.FlagConflictError on a duplicate name or shorthand,
	// since pflag would panic.
	Register func(fs *pflag.FlagSet, o *Options) error
	// Apply copies every changed flag onto the config. sep is the list
	// separator for the defaults of an optional struct a flag allocates.
	Apply func(cfg *C, fs *pflag.FlagSet, o *Options, sep string, set configulator.SetOrigin) error
}
```
<!-- /docgen:code -->
