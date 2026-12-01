# Fix problems

A message from configulator names the layer and the field that failed. Find the problem below, then follow the fix. The messages are produced by running real programs, and the exact text for each language is in the Go and Rust sections at the end of the page.

## Two flags have the same name

A config field and another flag use the same name or shorthand. The loader reports a conflict error and does not panic. Rename the flag of the field, skip the field, or change the name of the config file flag.

## A config file has an unknown key

The program rejects a key that no field has, or ignores it, depending on the language and the decoder. The message names the dotted path of the key. Fix the spelling, or allow unknown keys.

## The config file is missing

A file named with the `--config` flag, or named explicitly in the options, must exist, and there is no fallback to the search paths. A search path that does not exist is skipped without an error, unless the options require that a file be found. Search paths are relative to the working directory of the program, not to the binary.

## An environment variable does not parse

A value that cannot become the field type is a parse error that names the field, the variable and the underlying error. For a secret field the message shows a redacted value. Fix the value.

## An environment variable has no effect

The name is the prefix, then each level in upper case with `-` as `_`, joined by the separator. A program with the prefix `MYAPP_` ignores `HTTP_PORT`. A separator that differs from the one your deployment uses gives different names, such as `MYAPP_HTTP__PORT`. Print the table of names to compare. See [Names of keys, variables and flags](concepts/naming.md).

## A required setting is missing

Set the field in a file, with its environment variable or with its flag. The message names the dotted path of the field. An empty file sets nothing, and an empty value from the environment counts as set.

## The generator rejects a declaration

The generator stops on an empty default, a shorthand that is reserved for the config file flag or for help, and other declaration mistakes. Each message names the field. If your program renames the config file flag shorthand, declare the same shorthand to the generator.

## The README or sample config is stale

The check mode exits 1 and prints the command that fixes the file. Run that command and commit the result. See [Check docs in CI and pre-commit](guides/check-docs-in-ci.md).

## Go

The text below is real: each block is the output of a program in `v2/examples/guides/problems`, of the generator, or of the examples. The error types are listed in [Error types](reference/go/errors.md).

### A flag is already defined

A config field and another flag use the same name, so pflag would panic. `Bind` returns a `FlagConflictError` through `Load` instead:

<!-- docgen:output exec="cd v2/examples/guides/problems && go run . flag-conflict" -->
```text
*configulator.FlagConflictError
flag "http.port" is already defined; rename one of them (flag:"name" tag, FileOptions.FlagName) or skip the field with flag:"-"
```
<!-- /docgen:output -->

Fix it by renaming the field flag with a `flag:"name"` tag, or by skipping it with `flag:"-"`. If the clash is with the config file flag, set `FileOptions.FlagName`. The same error is returned for a duplicate shorthand.

### An unknown key in a config file

The default JSON decoder rejects keys that no field has. Here the file has `hots` where the field is `host`:

<!-- docgen:output exec="cd v2/examples/guides/problems && go run . unknown-key" -->
```text
*configulator.DecodeError
decoding unknown-key.json: http.hots: unknown key
```
<!-- /docgen:output -->

Fix the spelling in the file. To allow extra keys in JSON, register `jsonv2.Lenient` for `.json`. YAML and TOML decoders reject or ignore unknown keys by their own rules. See [Use JSON, YAML or TOML files](guides/file-formats.md).

### The config file is missing

A file named with `--config`, or with `FileOptions.Explicit`, must exist. There is no fallback to the search paths:

<!-- docgen:output exec="cd v2/examples/guides/problems && go run . missing-file" -->
```text
*configulator.MissingFileError
config file absent.json: stat absent.json: no such file or directory
```
<!-- /docgen:output -->

A search path that does not exist is skipped without an error. If a file must exist, set `RequireFound`, which gives a different error when no search path matches:

<!-- docgen:output exec="cd v2/examples/guides/problems && go run . no-file" -->
```text
*configulator.NoFileFoundError
no config file found; searched [absent.json]
```
<!-- /docgen:output -->

Search paths are relative to the working directory of the program, not to the binary.

### An environment variable does not parse

A value that cannot become the field type is a `ParseError` that names the field, the variable and the underlying error:

<!-- docgen:output exec="cd v2/examples/guides/problems && MYAPP_HTTP_PORT=eighty go run . bad-env" -->
```text
*configulator.ParseError
http.port: cannot parse "eighty" from MYAPP_HTTP_PORT: strconv.ParseUint: parsing "eighty": invalid syntax
```
<!-- /docgen:output -->

Fix the value. For a field tagged `secret:"true"` the message shows `(redacted)` in place of the value.

### An environment variable has no effect

The name is the prefix, then each level in upper case with `-` as `_`, joined by the separator. A program that sets the prefix `MYAPP_` ignores `HTTP_PORT`. Before v2.4.0 the separator default was `__`, so `MYAPP_HTTP__PORT` was the name. Print the names of your config with the table of the generator:

<!-- docgen:configulator pkg=internal/exampleconfig type=Config env=MYAPP_ -->
| Key         | Type    | Default     | Environment       | Flag          | Description                      |
|-------------|---------|-------------|-------------------|---------------|----------------------------------|
| `log-level` | string  | `info`      | `MYAPP_LOG_LEVEL` | `--log-level` | log level                        |
| `timeout`   | string  | `30s`       | `MYAPP_TIMEOUT`   | `--timeout`   | request timeout                  |
| `http.host` | string  | `localhost` | `MYAPP_HTTP_HOST` | `--http.host` | listen address                   |
| `http.port` | integer | `8080`      | `MYAPP_HTTP_PORT` | `--http.port` | listen port                      |
| `db.url`    | string  |             | `MYAPP_DB_URL`    | `--db.url`    | database URL (required) (secret) |
<!-- /docgen:configulator -->

See [Names of keys, variables and flags](concepts/naming.md).

### A required setting is missing

<!-- docgen:output exec="cd v2/examples/guides/firstconfig && go run . --config /dev/null" exit=1 -->
```text
db.url: required but not set by any layer
exit status 1
```
<!-- /docgen:output -->

Set the field in a file, with the environment variable or with the flag. The message names the dotted path of the field.

### The generator rejects short:"c"

The config file flag takes `-c`, and `-h` belongs to help, so a `short` tag cannot use either:

<!-- docgen:output exec="cd v2/examples/guides/problems && go tool configulator -dir ./bad/shortc -type Config" exit=1 -->
```text
configulator: count: short:"c" is the config file flag's shorthand (-c, --config); pick another letter, or set FileOptions.Shorthand and pass the same letter with -config-shorthand
```
<!-- /docgen:output -->

Pick another letter. If your program sets `FileOptions.Shorthand` or `FileOptions.FlagName`, pass the same value to the generator with `-config-shorthand` or `-config-flag`.

### The generator rejects an empty default

<!-- docgen:output exec="cd v2/examples/guides/problems && go tool configulator -dir ./bad/emptydefault -type Config" exit=1 -->
```text
configulator: Config.Name: empty default:"" tag; remove it
```
<!-- /docgen:output -->

Remove the tag. A field with no default starts at the zero value of its type.

### The generator wants a Validate method

<!-- docgen:output exec="cd v2/examples/guides/problems && go tool configulator -dir ./bad/novalidate -type Config" exit=1 -->
```text
configulator: Config: no Validate() error method; add one or pass -no-validate
```
<!-- /docgen:output -->

Add `func (c Config) Validate() error`, or pass `-no-validate`. See [Validate a config](guides/validate.md).

### The README or example config is stale

`-check` exits 1 and prints the command that fixes the file. Here a copy of the README table has a changed description:

<!-- docgen:output exec="cd v2/examples/guides/firstconfig && sed 's/listen port/listen PORT/' README.md > stale.md && go tool configulator -type Config -markdown -markdown-file stale.md -env-prefix MYAPP_ -check; echo exit status $?; rm stale.md" -->
```text
exit status 1
```
<!-- /docgen:output -->

Run the command that the message shows, and commit the result. See [Check docs in CI and pre-commit](guides/check-docs-in-ci.md).

### Generated code is out of date

If the build fails after you change a struct or upgrade configulator, run `go generate ./...` and commit `config_configulator.go`. The generated file and the library must come from the same version, which `go get -tool` keeps in step.

<!-- docgen:include repo=rust file=docs/troubleshooting.md section=Rust level=2 -->
## Rust

The messages below come from running `docs-examples/examples/errors.rs` with the case name as its argument, from the compile errors in `configulator/tests/ui` and the doctests of `docs-examples/src/troubleshoot_compile.rs`, and from the `configulator` command. Every error is a variant of `ConfigulatorError`; see [Errors](reference/rust/errors.md).

### Two flags have the same name

Two fields with one flag name, or a field and an arg of your own `clap::Command`, give `FlagConflict` from every load, not only from a run that passes the flag:

```text
flag "port" is already defined; rename one of them (flag = "name", FileOptions::flag_name) or skip the field with flag = "-"
```

A shorthand that is taken:

```text
flag "verbose": shorthand "v" is already used by flag "version"
```

Rename the flag with `flag = "name"`, skip it with `flag = "-"`, or change the config file flag with `FileOptions::flag_name`. Two fields of one struct with the same `short` are a compile error:

```
error: short = 'p' is already used by field "listen"
 --> tests/ui/short-duplicate.rs:9:5
  |
9 |     peer: u16,
  |     ^^^^
```

### A config file has an unknown key

The decoder rejects a key that no field has, and the message names the key and the keys that exist:

```text
decoding docs-examples/data/unknown-key.yaml: log-levle: unknown field `log-levle`, expected `log-level` or `http`
```

Fix the spelling, or add `#[configulator(allow_unknown_fields)]` to the struct to accept extra keys. YAML `<<` merge keys are unknown keys too. A value of the wrong type gives the same kind of error, `DecodeError`, with the path of the key:

```text
decoding docs-examples/data/wrong-type.yaml: http.port: invalid type: string "eighty", expected an integer at line 2 column 9
```

### The config file is missing

A file named with `--config` or `FileOptions::explicit` must exist. There is no fallback to the search paths:

```text
config file missing.yaml: No such file or directory (os error 2)
```

A search path that does not exist is skipped. With `error_if_not_found` set, the load fails when no search path holds a file:

```text
no config file found; searched [config.yaml /etc/example/config.yaml]
```

A search path that exists and cannot be read, such as a directory, is always an error:

```text
config search path docs-examples/data: Is a directory (os error 21)
```

Search paths are relative to the working directory of the program, not to the binary.

### An environment variable does not parse

The error names the key, the value and the variable. For a `secret` field the value is `(redacted)`:

```text
http.port: cannot parse "eighty" from MYAPP_HTTP_PORT: invalid digit found in string
```

Fix the value. A flag gives the same error with the flag as its source:

```text
http.port: cannot parse "eighty" from --http.port: invalid digit found in string
```

### An environment variable has no effect

The name is the prefix as given, then each level uppercased with `-` as `_`, joined by the separator. A variable that matches no field is not an error, so a wrong prefix or separator is silent. A program with the separator `__` ignores `MYAPP_HTTP_PORT`:

```text
log-level = info
http.host = localhost
http.port = 8080
workers = 4
metrics = true
dsn = (redacted)
```

Print the table of names, with the same prefix and separators the code uses:

| Key         | Type    | Default     | Environment          | Flag             | Description           |
|-------------|---------|-------------|----------------------|------------------|-----------------------|
| `log-level` | string  | `info`      | `MYAPP_LOG_LEVEL`    | `--log-level`    | log level             |
| `http.host` | string  | `localhost` | `MYAPP_HTTP__HOST`   | `--http-host`    | listen address        |
| `http.port` | integer | `8080`      | `MYAPP_HTTP__PORT`   | `--http-port`    | listen port           |
| `workers`   | integer | `4`         | `MYAPP_WORKERS`      | `--workers`      | worker count          |
| `metrics`   | boolean | `true`      | `MYAPP_METRICS`      | `--metrics`      | serve metrics         |
| `dsn`       | string  |             | `MYAPP_DATABASE_URL` | `--database-url` | database URL (secret) |

A prefix with a lowercase letter, or a separator with a `-`, fails before any variable is read:

```text
EnvironmentVariableOptions.Prefix "myapp_": must be uppercase; env names are constructed uppercase and a lowercase prefix can never match
```

The prefix must be uppercase and include its trailing separator. An empty `separator` means `_`. See [Derive attributes](reference/rust/attributes.md) for `env`.

### A required setting is missing

The message names the dotted path of the field. Set it in a file, with its variable or with its flag:

```text
database.url: required but not set by any layer
```

An empty file sets nothing, and an empty value from the environment counts as set.

### The generator rejects a declaration

The derive rejects a bad declaration when the program compiles, and the `configulator` command rejects the same declarations with the same message and exit code 1. A shorthand that two fields share:

```
error: short = 'p' is already used by field "listen"
 --> tests/ui/short-duplicate.rs:9:5
  |
9 |     peer: u16,
  |     ^^^^
```

```text
configulator: Ports.peer: short = 'p' is already used by field "listen"
```

An empty `default`:

```
error: empty default; remove it, the field's zero value is used without a default
 --> tests/ui/empty-default.rs:5:45
  |
5 |     #[configulator(name = "user", default = "")]
  |                                             ^^
```

```text
configulator: Greeting.user: empty default; remove it, the field's zero value is used without a default
```

Remove the attribute. A field with no default starts at the zero value of its type. The shorthand `c` belongs to the config file flag:

```
error: short = 'c' is the --config shorthand; pick another, or set #[configulator(config_shorthand = "...")] to the shorthand FileOptions uses ("" if the app has no config file)
 --> tests/ui/short-config.rs:6:5
  |
6 |     concurrency: u32,
  |     ^^^^^^^^^^^
```

```text
configulator: Workers.concurrency: short = 'c' is the --config shorthand; pick another, or set #[configulator(config_shorthand = "...")] to the shorthand FileOptions uses ("" if the app has no config file)
```

Pick another letter. If `FileOptions::shorthand` is not `c`, set `config_shorthand` on the struct to the letter it uses. `-h` and `-V` are taken too, and a clash with them is `FlagConflict` at load.

### The README or sample is stale

`--check` exits 1 and prints the command that fixes the file. Here a sample was written before `http.port` had a description:

```text
configulator: docs-examples/data/stale-sample.yaml is out of date; run configulator --dir docs-examples --type AppConfig --sample --sample-file docs-examples/data/stale-sample.yaml
```

Run the command that the message shows and commit the result. See [The configulator command](reference/rust/command-line.md).

### The generated code is out of date

In Rust the derive generates the loading code again on every build, so the code cannot go stale. Only the README table and the sample config are generated files. Run the commands of the previous problem after you change a struct or upgrade `configulator-rs`, and install the `configulator-cli` version that `Cargo.lock` names.

### A nested struct has no `nested` attribute

A field whose type is a struct with `#[derive(Config)]` needs `nested`. Without it, the compiler treats the type as a scalar and asks for `FromStr`:

```rust
use configulator::Config;

#[derive(Config, Debug)]
pub struct Inner {
    #[configulator(name = "port", default = "8080")]
    pub port: u16,
}

#[derive(Config, Debug)]
pub struct Outer {
    #[configulator(name = "inner")]
    pub inner: Inner,
}
```

The build fails with error E0277, ``the trait bound `Inner: FromStr` is not satisfied``, at the field or call.

Add `nested` to the attribute of the field, as in `#[configulator(name = "inner", nested)]`.

### `load()` needs a `Validate` impl

`load`, `load_with_report` and `load_with_matches` run `Validate`. A config type without an impl does not compile:

```rust
use configulator::{Config, Configulator};

#[derive(Config, Debug)]
pub struct Plain {
    #[configulator(name = "port", default = "8080")]
    pub port: u16,
}

let _ = Configulator::<Plain>::new().load();
```

The build fails with error E0277, ``the trait bound `Plain: Validate` is not satisfied``, at the field or call.

Implement `Validate` for the type, or call `load_without_validation()`.

### A test reads the arguments of the test harness

With `with_cli_flags` on and no `with_cli_args`, the loader parses the arguments of the process. Under `cargo test` these are the harness's own, so a flag such as `--nocapture` is an unknown argument:

```rust
use std::collections::HashMap;

use docs_examples::test_config::configure;

fn main() {
    let env = HashMap::from([("MYAPP_DB_URL".to_string(), "x".to_string())]);
    match configure(vec![]).with_env_vars(env).load() {
        Ok(config) => println!("loaded {config:?}"),
        Err(e) => println!("{e}"),
    }
}
```

```text
error: unexpected argument '--nocapture' found

Usage: troubleshoot-args [OPTIONS]

For more information, try '--help'.
```

Always pass `with_cli_args`, even `vec![]`. See [Test code that loads config](https://github.com/USA-RedDragon/configulator-rs/blob/16bfa9d0a2185e20563a9b0562b45a9500d67bb4/docs/guides/test-config-loading.md).

### Related

- [Handle load errors](https://github.com/USA-RedDragon/configulator-rs/blob/16bfa9d0a2185e20563a9b0562b45a9500d67bb4/docs/guides/load-errors.md)
- [Errors](reference/rust/errors.md)
<!-- /docgen:include -->
