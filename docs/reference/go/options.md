# Options

The structs that set up the file layer, the environment layer and the flag names. The Go API pages have the rest: [Package configulator](configulator.md).

## FileOptions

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

- `Search` lists paths that are tried in order. The first readable file wins, and a missing path is skipped.
- `Explicit` is a path that must exist. When it is set, `Search` is ignored. The `--config` flag has the same effect.
- `RequireFound` makes `Load` fail when no search path matched.
- `Decoders` maps lower-case file extensions to decoders. With no decoders, `.json` uses the strict `encoding/json/v2` decoder and any other extension is an error.
- `FlagName` and `Shorthand` rename the config file flag. The shorthand is for the pflag adapter only.

<!-- docgen:doc pkg=. name=Decoders -->
Decoders maps lowercase file extensions (with the dot) to decoders. Register both ".yml" and ".yaml" if you want both. A nil Decoders means strict encoding/json/v2 for ".json" and an error for anything else.
<!-- /docgen:doc -->

## EnvironmentVariableOptions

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

A prefix with a lower-case letter, or a separator that contains `-`, is a `BadEnvOptionsError` when the config loads. With `nil` options the prefix is empty and the separator is `_`.

## Flag options

The flag packages take an `Options` value as the last argument of `Bind`. It can be `nil`.

<!-- docgen:code file=v2/flags/pflag/bind.go symbol=Options -->
```go
type Options struct {
	// Separator joins nested levels in flag names. Default "." (--http.port).
	Separator string
}
```
<!-- /docgen:code -->

<!-- docgen:code file=v2/flags/std/bind.go symbol=Options -->
```go
type Options struct {
	// Separator joins nested levels in flag names. Default "." (-http.port).
	Separator string
}
```
<!-- /docgen:code -->

## Methods of Configulator

| Method | What it does |
|---|---|
| `WithFile` | Turns on the file layer |
| `WithEnvironmentVariables` | Turns on the environment layer |
| `WithArraySeparator` | Sets the separator of lists in the environment and in defaults |
| `WithContext` and `FromContext` | Store the configulator in a context, and read it back |
| `WithEnviron` | Replaces the environment lookup, for tests |
| `WithReadFile` | Replaces the file reader, for tests |
| `Load` | Applies every layer and calls `Validate` |
| `LoadWithoutValidation` | Applies every layer and skips `Validate` |
| `Default` | Returns the defaults alone |
| `Report` | Returns where each value came from |
