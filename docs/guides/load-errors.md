# Handle load errors

The load fails with a typed error, so a program can tell a bad environment variable from a missing file and print a message that fits. This guide lists the kinds of failure, what each one means and how to fix it.

## Kinds of failure

- **Parse error.** A value from the environment, a flag or a default could not be parsed into its field, for example `abc` for a port. The error names the field path, the source (variable, flag or default), the raw input and the cause. For a secret field the input shows as `(redacted)`. Fix the value, or the type of the field.
- **Decode error.** The decoder for the config file failed, for example on malformed syntax or a value of the wrong type. The error names the file. Fix the file.
- **Unknown key.** The file has a key that no field matches. The error names the dotted path of the key. Fix the spelling, or remove the key. How strict the loader is about unknown keys depends on the language. In Go it depends on the file format and decoder, as listed in [Spec](../concepts/spec.md). In Rust an unknown key is rejected unless the struct allows unknown keys, and it arrives as a decode error and not as a separate kind.
- **Missing explicit file.** The file named by `--config` or by the program does not exist or cannot be read. The search paths are not tried instead. Pass a file that exists.
- **Search path unreadable.** A search path exists but cannot be read, for example because it is a directory. A search path that does not exist is skipped without an error. Remove or fix the path.
- **No file found.** The program requires a file and no search path matched. The error lists the searched paths. Create a file in one of them, or pass `--config`.
- **Required missing.** A required field has no value from any layer. The error names the field. Set it in the file, the environment or a flag. See [Require a setting](required-settings.md).
- **Bad environment options.** The environment options cannot produce a matching variable name: a prefix that is not uppercase, or a separator that contains `-`. The error names the option and the reason. Fix the program's options. See [Read environment variables](environment-variables.md).
- **Flag conflict.** A flag name or shorthand is taken, either on the flag set already or by another config field. The error names the flag. Rename one of the two. The load returns this error and does not panic.
- **Command line.** The flag parser rejected the arguments, or they ask for help or the version. In some languages this happens before the load.

The load also returns the error from your own validation check. See [Validate a config](validate.md) for how it is returned.

## What the load returns

Each error carries the data that a program needs to react, such as the path, the source and the searched locations. The messages name the field and the source, so an operator can find the setting. The text can change between versions, so match on the kind of failure and read its fields instead of reading the message.

What a failed load returns depends on the language. In Go it returns the defaults plus every layer that completed, without the layer that failed, next to the error. In Rust it returns only the error. A layer that fails part-way contributes nothing. See [Layers and precedence](../concepts/layers.md).

## Pitfalls

**Treating a missing default file as an error.** A missing search path is skipped, and only an explicit file is an error. Require a found file when the program cannot run without one.

**Reading the message to decide what happened.** Use the kind of the error.

**Expecting a bad file value to arrive as a parse error.** The file layer reports it as a decode error that holds the inner cause.

## Related

- [Validate a config](validate.md) covers errors from your own validation check.
- [Load a config file](load-a-config-file.md) covers the file layer and its options.
- [Use command-line flags](command-line-flags.md) shows how to print these errors once.
- [Errors reference](../reference/go/errors.md) lists every type.
- [Troubleshooting](../troubleshooting.md) covers common symptoms.

## Go

Each failure above is an error type of the `configulator` package: `ParseError`, `DecodeError`, `UnknownKeyError`, `OpaqueSpellingError`, `MissingFileError`, `SearchPathError`, `NoFileFoundError`, `RequiredError`, `BadEnvOptionsError` and `FlagConflictError`. This guide triggers every one in a runnable program and in a test, shows the message of each, and shows how to match them with `errors.As`.

### 1. The config

The struct has a required field, a duration, a nested port with a shorthand and a secret:

<!-- docgen:code file=v2/examples/guides/loaderrors/main.go symbol=Config -->
```go
type Config struct {
	Token   string        `name:"token" required:"true" secret:"true" description:"API token"`
	Timeout time.Duration `name:"timeout" default:"30s" description:"request timeout"`
	HTTP    HTTP          `name:"http"`
}
```
<!-- /docgen:code -->

<!-- docgen:code file=v2/examples/guides/loaderrors/main.go symbol=HTTP -->
```go
type HTTP struct {
	Port uint16 `name:"port" short:"p" default:"8080" description:"listen port"`
}
```
<!-- /docgen:code -->

### 2. Match an error type

`errors.As` finds a type anywhere in the chain. The program uses one small generic helper for all of its checks:

<!-- docgen:code file=v2/examples/guides/loaderrors/main.go symbol=as -->
```go
func as[T error](err error) bool {
	var target T
	return errors.As(err, &target)
}
```
<!-- /docgen:code -->

In your own program the same check is a few lines at the call site:

```go
cfg, err := c.Load()
var missing *configulator.MissingFileError
var req *configulator.RequiredError
switch {
case errors.As(err, &missing):
	log.Fatalf("pass --config with a file that exists: %s", missing.Path)
case errors.As(err, &req):
	log.Fatalf("set %s in the file, the environment or a flag", req.Path)
case err != nil:
	log.Fatal(err)
}
```

### 3. Trigger each error

Each scenario is a table row with the input that causes one error. The environment, the files and the options are injected, so nothing touches the disk:

<!-- docgen:code file=v2/examples/guides/loaderrors/main.go region=scenarios -->
```go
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
```
<!-- /docgen:code -->

The output has the message of each error, its Go type and whether `errors.As` matched the type the scenario names:

<!-- docgen:output exec="cd v2/examples/guides/loaderrors && go run ." -->
```text
ParseError from an env var
  http.port: cannot parse "eighty" from MYAPP_HTTP_PORT: strconv.ParseUint: parsing "eighty": invalid syntax
  *configulator.ParseError, errors.As matches: true
ParseError from a JSON file
  http.port: cannot parse "eighty" from config.json: expected a number, got string
  *configulator.DecodeError, errors.As matches: true
DecodeError from malformed JSON
  decoding config.json: jsontext: unexpected EOF within "/http" after offset 9
  *configulator.DecodeError, errors.As matches: true
UnknownKeyError from a misspelled key
  decoding config.json: http.prot: unknown key
  *configulator.DecodeError, errors.As matches: true
OpaqueSpellingError from a TOML table where a string belongs
  timeout: expected a text scalar (e.g. "30s"), got a nested table/mapping
  *configulator.OpaqueSpellingError, errors.As matches: true
MissingFileError from an explicit file
  config file missing.json: open missing.json: file does not exist
  *configulator.MissingFileError, errors.As matches: true
SearchPathError from a directory
  config search path config.json: read config.json: is a directory
  *configulator.SearchPathError, errors.As matches: true
NoFileFoundError with RequireFound
  no config file found; searched [config.json]
  *configulator.NoFileFoundError, errors.As matches: true
RequiredError from an unset field
  token: required but not set by any layer
  *configulator.RequiredError, errors.As matches: true
BadEnvOptionsError from a lowercase prefix
  EnvironmentVariableOptions.Prefix "myapp_": must be uppercase; env names are constructed uppercase and a lowercase prefix can never match
  *configulator.BadEnvOptionsError, errors.As matches: true
FlagConflictError from a taken flag name
  flag "http.port" is already defined; rename one of them (flag:"name" tag, FileOptions.FlagName) or skip the field with flag:"-"
  *configulator.FlagConflictError, errors.As matches: true
FlagConflictError from a taken shorthand
  flag "http.port": shorthand "p" is already used by flag "verbose"
  *configulator.FlagConflictError, errors.As matches: true
```
<!-- /docgen:output -->

The Go type on the second line is what `Load` returned. When it differs from the scenario name, the named type is inside it: the file layer wraps a bad value or an unknown key in a `DecodeError`, and `errors.As` still finds the inner type. The test of this example runs every scenario and checks the fields of each error, such as `ParseError.Source` and `FlagConflictError.Existing`.

### Fields of the error types

- `ParseError` has `Path`, `Source`, `Value` and `Err`. `Value` is `(redacted)` for a secret field. A bad value in a JSON file is a `ParseError` inside a `DecodeError`.
- `DecodeError` has `Path`, the file, and `Err`. For a bad value or an unknown key in the generated JSON code, `Err` is a `ParseError` or an `UnknownKeyError`, and the message is the inner one.
- `UnknownKeyError` has `Path`, the dotted path of the key. It always arrives wrapped in a `DecodeError`.
- `OpaqueSpellingError` has `Hint`. It is returned when a field that reads a text value, such as a duration, is written as a nested table or mapping in the file. The error shows the form that works, and the fix is to write the value as one string.
- `MissingFileError` has `Path` and `Searched`. It unwraps to the file system error, so `errors.Is(err, fs.ErrNotExist)` works on it.
- `NoFileFoundError` is returned when `RequireFound` is set. It has `Searched`.
- `RequiredError` has `Path`.
- `BadEnvOptionsError` has `Field`, `Value` and `Reason`.
- `FlagConflictError` has `Flag`, `Shorthand` and `Existing`.

### Go pitfalls

**Matching with the wrong target.** The error types have pointer receivers, so the target is a pointer variable: `var pe *configulator.ParseError`, passed as `&pe`. A target of the plain struct type is not an error type, and `go vet` rejects it.

**Comparing the type of `err` directly.** `err.(*configulator.ParseError)` fails for a bad value in a JSON file, because the file layer returned a `DecodeError` that holds it. Use `errors.As`.

**Printing the error twice with cobra.** Set `SilenceErrors` on the command, as shown in [Use command-line flags](command-line-flags.md).

See [Package configulator](../reference/go/configulator.md) and [Errors](../reference/go/errors.md).
