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

<!-- docgen:include repo=rust file=docs/guides/load-errors.md section=Rust level=2 -->
## Rust

`load()` returns `Result<C, ConfigulatorError>`. A failed load returns no config: there is no partly filled struct next to the error, so a program either has a complete config or an error to report. Each failure is a variant of the enum, and the variant carries the data a program needs. [Errors](../reference/rust/errors.md) lists every variant and what returns it.

### 1. Match the error

`ConfigulatorError` is `#[non_exhaustive]`, so a `match` needs a last arm for the variants a later version adds. Match the kinds the program reacts to, and print the rest:

```rust
fn handle(result: Result<AppConfig, ConfigulatorError>) -> String {
    match result {
        Ok(config) => format!("loaded {config:?}"),
        Err(ConfigulatorError::CLIError(e)) => {
            format!("clap kind {:?}, exit code {}", e.kind(), e.exit_code())
        }
        Err(ConfigulatorError::ParseError {
            path,
            source,
            value,
            message,
        }) => format!("path={path} source={source} value={value} message={message}"),
        Err(ConfigulatorError::Required { path }) => format!("required path={path}"),
        Err(e) => format!("other: {e}"),
    }
}
```

### 2. Handle the command line

`--help`, `--version` and a bad flag all arrive as `CLIError`. It holds a `clap::Error`, and `e.exit()` prints the text and exits the way a clap program does: code 0 for `--help` and `--version`, code 2 for a usage error. A program that treats `CLIError` like any other failure prints an error for `--help` and exits 1. With `--help` as the argument:

```text
clap kind DisplayHelp, exit code 0
```

A flag that does not exist:

```text
clap kind UnknownArgument, exit code 2
```

A program that only needs the command line arm calls `e.exit()` there and prints every other error:

```rust
fn main() {
    let result = Configulator::<AppConfig>::new()
        .with_file(FileOptions {
            paths: vec!["config.yaml".into()],
            ..FileOptions::new(serde_loader(|s| serde_yaml_ng::from_str(s)))
        })
        .with_environment_variables(EnvironmentVariableOptions {
            prefix: "MYAPP_".into(),
            separator: "_".into(),
        })
        .with_cli_flags(CLIFlagOptions {
            separator: ".".into(),
        })
        .load_without_validation();
    let config = match result {
        Ok(config) => config,
        Err(ConfigulatorError::CLIError(e)) => e.exit(),
        Err(e) => {
            eprintln!("error: {e}");
            std::process::exit(1);
        }
    };
    print!("{}", config.print_config());
}
```

### 3. Read the fields

A `ParseError` has `path`, `source`, `value` and `message`. `source` is the variable name, the `--flag` or `default tag`, and `value` is `(redacted)` for a `secret` field. A `Required` error has the dotted `path` of the field. `handle` above reads these fields. With `MYAPP_HTTP_PORT=eighty`:

```text
path=http.port source=MYAPP_HTTP_PORT value=eighty message=invalid digit found in string
```

### 4. Downcast a validation error

`ValidationError` holds the `Box<dyn Error + Send + Sync>` that your `Validate` returned, with no wrapper. Call `downcast_ref` on it to get your own type back:

```rust
fn describe_validation(result: Result<Ranged, ConfigulatorError>) -> String {
    match result {
        Err(ConfigulatorError::ValidationError(cause)) => {
            match cause.downcast_ref::<OutOfRange>() {
                Some(range) => format!("value={} max={}", range.value, range.max),
                None => format!("other validation error: {cause}"),
            }
        }
        Err(e) => format!("other: {e}"),
        Ok(config) => format!("loaded {config:?}"),
    }
}
```

```text
value=100 max=64
```

### 5. The kinds of failure

Each message below is the `Display` text of the variant, from one run of the `errors` example with the case name as its argument. Match on the variant and read its fields, because the text can change between versions.

**`no-file-found`**: `FileNotFound { searched }`. The program requires a file (`error_if_not_found`) and no search path held one.

```text
no config file found; searched [config.yaml /etc/example/config.yaml]
```

**`search-path-unreadable`**: `SearchPathUnreadable { path, message }`. A search path exists but cannot be read. A path that does not exist is skipped.

```text
config search path docs-examples/data: Is a directory (os error 21)
```

**`decode`**: `DecodeError { path, message }`. The file was read and a value has the wrong type. `path` is the file.

```text
decoding docs-examples/data/wrong-type.yaml: http.port: invalid type: string "eighty", expected an integer at line 2 column 9
```

**`unknown-key`**: `DecodeError { path, message }`. The file has a key that no field has. Add `allow_unknown_fields` to the struct to accept it.

```text
decoding docs-examples/data/unknown-key.yaml: log-levle: unknown field `log-levle`, expected `log-level` or `http`
```

**`explicit-file`**: `ExplicitFileError { path, message }`. The file named by `--config` or `FileOptions::explicit` cannot be read. The search paths are not tried.

```text
config file missing.yaml: No such file or directory (os error 2)
```

**`parse-env`**: `ParseError { path, source, value, message }`. A value from an environment variable does not parse.

```text
http.port: cannot parse "eighty" from MYAPP_HTTP_PORT: invalid digit found in string
```

**`parse-flag`**: `ParseError { path, source, value, message }`. A value from a flag does not parse.

```text
http.port: cannot parse "eighty" from --http.port: invalid digit found in string
```

**`bad-env-options`**: `BadEnvOptions { field, value, reason }`. The prefix has a lowercase letter or the separator has a `-`.

```text
EnvironmentVariableOptions.Prefix "myapp_": must be uppercase; env names are constructed uppercase and a lowercase prefix can never match
```

**`required`**: `Required { path }`. No layer set a `required` field.

```text
database.url: required but not set by any layer
```

**`validation`**: `ValidationError(cause)`. Your `Validate` returned an error.

```text
validation error: min (10) must not be greater than max (8)
```

**`unknown-flag`**: `CLIError(e)`. clap rejected the arguments.

```text
error: unexpected argument '--http.prot' found

  tip: a similar argument exists: '--http.port'

Usage: errors --http.port <http.port>

For more information, try '--help'.
```

**`flag-conflict`**: `FlagConflict { flag, shorthand, existing }`. Two fields have one flag name.

```text
flag "port" is already defined; rename one of them (flag = "name", FileOptions::flag_name) or skip the field with flag = "-"
```

**`shorthand-conflict`**: `FlagConflict { flag, shorthand, existing }`. A field `short` is taken by an arg of the command passed to `with_cli_command`.

```text
flag "verbose": shorthand "v" is already used by flag "version"
```

### Pitfalls

**Matching without a catch-all arm.** The enum is `#[non_exhaustive]`, so a `match` with every current variant and no `_` arm does not compile outside the crate.

**Treating `CLIError` as a failure.** `--help` and `--version` come back as errors. Call `e.exit()`.

**Expecting a partial config.** A failed load returns only the error. Fix the input, or fall back to `Configulator::defaults()` if the program can run on defaults, which skips the `required` check.

**Reading the message to decide what happened.** Match the variant. The message is for people.

### Related

- [Errors reference](../reference/rust/errors.md) lists every variant.
- [Troubleshooting](https://github.com/USA-RedDragon/configulator-rs/blob/16bfa9d0a2185e20563a9b0562b45a9500d67bb4/docs/troubleshooting.md) covers common symptoms.
- [Test code that loads config](https://github.com/USA-RedDragon/configulator-rs/blob/16bfa9d0a2185e20563a9b0562b45a9500d67bb4/docs/guides/test-config-loading.md) shows how to assert on these errors.
<!-- /docgen:include -->
