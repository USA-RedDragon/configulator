<!-- docgen:include repo=rust file=docs/reference/errors.md level=1 -->
# Errors

Each variant of `ConfigulatorError`, what returns it, and its message. Every message on this page comes from a run of [`docs-examples/examples/errors.rs`](https://github.com/USA-RedDragon/configulator-rs/blob/16bfa9d0a2185e20563a9b0562b45a9500d67bb4/docs-examples/examples/errors.rs), with the case name as its argument.

````rust
/// Errors that can occur during configuration loading.
#[derive(Debug)]
#[non_exhaustive]
pub enum ConfigulatorError {
    /// No config file was found in any of the search paths and
    /// `error_if_not_found` was set.
    #[cfg(feature = "file")]
    FileNotFound {
        /// The search paths, in order.
        searched: Vec<std::path::PathBuf>,
    },
    /// A search path exists but could not be read, for example because it
    /// is a directory. Never skipped like a missing path.
    #[cfg(feature = "file")]
    SearchPathUnreadable {
        /// The search path.
        path: std::path::PathBuf,
        /// The underlying IO failure.
        message: String,
    },
    /// A config file was read but its contents could not be decoded.
    #[cfg(feature = "file")]
    DecodeError {
        /// The file that failed to decode.
        path: std::path::PathBuf,
        /// The decoder's error.
        message: String,
    },
    /// An explicitly named config file (`--config` or
    /// [`FileOptions::explicit`](crate::FileOptions::explicit)) could not
    /// be read.
    #[cfg(feature = "file")]
    ExplicitFileError {
        /// The path as given.
        path: std::path::PathBuf,
        /// The underlying IO failure.
        message: String,
    },
    /// A value from the environment, a flag, or a `default` attribute could
    /// not be parsed.
    ParseError {
        /// The dotted config path, such as `http.port`.
        path: String,
        /// Where the value came from: the env var, the `--flag`, or
        /// `default tag`.
        source: String,
        /// The offending value; `(redacted)` for `secret` fields.
        value: String,
        /// The underlying parse failure.
        message: String,
    },
    /// Invalid [`EnvironmentVariableOptions`](crate::EnvironmentVariableOptions):
    /// the prefix must be uppercase and the separator must not contain `-`.
    #[cfg(feature = "env")]
    BadEnvOptions {
        /// `Prefix` or `Separator`.
        field: &'static str,
        /// The rejected value.
        value: String,
        /// Why it was rejected.
        reason: &'static str,
    },
    /// A `required` field was not set by any layer.
    Required {
        /// The dotted config path of the missing field.
        path: String,
    },
    /// Validation failed.
    ValidationError(Box<dyn std::error::Error + Send + Sync>),
    /// CLI parsing failed, or `--help`/`--version` was passed. Call
    /// [`clap::Error::exit`] on it to print and exit like a normal clap
    /// app:
    ///
    /// ```rust,ignore
    /// let config = match configulator.load() {
    ///     Ok(c) => c,
    ///     Err(ConfigulatorError::CLIError(e)) => e.exit(),
    ///     Err(e) => return Err(e.into()),
    /// };
    /// ```
    #[cfg(feature = "cli")]
    CLIError(clap::Error),
    /// Two CLI flags share a long name or shorthand: two fields, a field
    /// and `--config`, or a field and an arg on a custom `clap::Command`.
    #[cfg(feature = "cli")]
    FlagConflict {
        /// The flag being added.
        flag: String,
        /// The clashing shorthand, or `None` when the long name clashes.
        shorthand: Option<char>,
        /// The flag that already has the name or shorthand.
        existing: String,
    },
}
````

The enum is `#[non_exhaustive]`, so a `match` on it needs a last arm `Err(e) => ...`. Most programs match only `CLIError` and print the rest:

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

## Config file

These need the `file` feature.

### `FileNotFound`

No search path in `FileOptions::paths` held a file, and `error_if_not_found` is `true`. With it `false`, the default, the load goes on with no file.

```text
no config file found; searched [config.yaml /etc/example/config.yaml]
```

### `SearchPathUnreadable`

A search path exists but cannot be read, such as a directory or a file without read permission. Only a missing path is skipped.

```text
config search path docs-examples/data: Is a directory (os error 21)
```

### `ExplicitFileError`

The file given with `--config`, or in `FileOptions::explicit`, cannot be read. That file must exist, and the search paths are not tried.

```text
config file missing.yaml: No such file or directory (os error 2)
```

### `DecodeError`

The file was read, and the loader could not turn it into the config.

The message starts with the file and then the path of the key. A value of the wrong type:

```text
decoding docs-examples/data/wrong-type.yaml: http.port: invalid type: string "eighty", expected an integer at line 2 column 9
```

A key the struct does not have, unless the struct has `allow_unknown_fields`:

```text
decoding docs-examples/data/unknown-key.yaml: log-levle: unknown field `log-levle`, expected `log-level` or `http`
```

## Values

### `ParseError`

A value from an environment variable, a flag, or a `default` does not parse as the type of its field. The message of the type's `FromStr` error is last.

The message names the key, the value, and where the value came from. From an environment variable:

```text
http.port: cannot parse "eighty" from MYAPP_HTTP_PORT: invalid digit found in string
```

From a flag:

```text
http.port: cannot parse "eighty" from --http.port: invalid digit found in string
```

A `default` that does not parse fails every load, with `default tag` as the source. The value of a `secret` field shows as `(redacted)`.

### `Required`

A `required` field was set by no layer. The path is the full key, with an index or map key for a field inside a collection, such as `servers[1].addr`.

```text
database.url: required but not set by any layer
```

### `ValidationError`

Your `Validate` implementation returned an error.

Returned by `load`, `load_with_report` and `load_with_matches`, with the error of your [`Validate`](builder.md#validate) after `validation error: `:

```text
validation error: min (10) must not be greater than max (8)
```

## Settings of the builder

### `BadEnvOptions`

The `EnvironmentVariableOptions` are not usable: the prefix has a lowercase letter, or the separator has a `-`. The load fails before it reads any variable.

```text
EnvironmentVariableOptions.Prefix "myapp_": must be uppercase; env names are constructed uppercase and a lowercase prefix can never match
```

Needs the `env` feature.

## Command line

These need the `cli` feature.

### `CLIError`

clap could not parse the arguments, or the arguments ask for `--help` or `--version`.

The message is clap's. A flag the program does not have:

```text
error: unexpected argument '--http.prot' found

  tip: a similar argument exists: '--http.port'

Usage: errors --http.port <http.port>

For more information, try '--help'.
```

`--help` and `--version` come back as a `CLIError` too, holding the help or version text. `e.exit()` prints the text and exits 0 for those, and prints the error and exits 2 for the others.

### `FlagConflict`

Two flags have the same long name or the same shorthand: two fields, a field and `--config`, a field and `-h` or `-V`, or a field and an arg of the command passed to `with_cli_command`.

Two fields with one flag name:

```text
flag "port" is already defined; rename one of them (flag = "name", FileOptions::flag_name) or skip the field with flag = "-"
```

A field `short` that an arg of the command passed to `with_cli_command` already uses:

```text
flag "verbose": shorthand "v" is already used by flag "version"
```

The check runs before parsing, on the root command and on each subcommand, so the conflict fails every load, not only the runs that pass the flag. A `short = 'c'` that collides with `--config` is caught earlier, at compile time; see [Derive attributes](attributes.md#short--c).
<!-- /docgen:include -->
