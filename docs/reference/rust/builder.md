<!-- docgen:include repo=rust file=docs/reference/builder.md level=1 -->
# Builder methods

The methods of `Configulator`, the options each layer takes, and the `Report` that says where each value came from. For the attributes on your config struct, see [Derive attributes](attributes.md). For the errors that loading returns, see [Errors](errors.md).

A load starts with `Configulator::<YourConfig>::new()`, turns on the layers it needs, and ends with one of the `load` methods:

```rust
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
```

Each `with_` method takes the builder by value and returns it, so the calls chain. A layer that you do not turn on is not read: with no `with_cli_flags`, the program's arguments are left alone.

## Create

### `Configulator::new()`

Create a new builder.

`Configulator::default()` is the same.

## Turn on layers

The layers apply in this order, and a later one wins: defaults, the config file, environment variables, flags.

### `with_file(FileOptions<C>)`

Enable loading from a config file.

The `FileOptions` must include a `FileLoader`
implementation that parses the file contents. Use
`serde_loader` for any serde-compatible format.

Needs the `file` feature. See [`FileOptions`](#fileoptions).

### `with_environment_variables(EnvironmentVariableOptions)`

Enable loading from environment variables. Each field reads one
variable, named from the prefix and the field's path. Lists split on
the array separator.

Needs the `env` feature. See [`EnvironmentVariableOptions`](#environmentvariableoptions).

### `with_cli_flags(CLIFlagOptions)`

Enable loading from CLI flags. Each scalar and list field gets a long
flag named from its path, and a shorthand if it has `short`. A list
flag repeats (`--tag a --tag b`). A bool flag takes its value only
with `=` (`--debug`, `--debug=false`).

Needs the `cli` feature. See [`CLIFlagOptions`](#cliflagoptions).

### `with_cli_command(clap::Command)`

Provide a custom `clap::Command` as the base for CLI flag parsing.

Configulator will add its own config arguments to this command,
allowing you to define additional flags, set the app name/version,
or customize help output.

Custom args must not share a long name or shorthand with a config
flag. Loading returns `ConfigulatorError::FlagConflict` if one does.

Needs the `cli` feature. Give the command a name and `.version(...)` to get `--version`. Subcommands and positional args on this command come back from [`load_with_matches`](#load_with_matches).

### `with_matches(clap::ArgMatches)`

Read CLI flags from matches the app already parsed, instead of
parsing the args again. Build the command with
`command`, parse it, dispatch subcommands, then pass
the root matches (or a subcommand's: config flags are global, so
they are in both). Turns on the CLI layer, with `.` as the
separator unless `with_cli_flags` sets one.

Needs the `cli` feature.

### `with_array_separator(impl Into<String>)`

Set the separator used to split list values in env vars and
`default` attributes (`,` by default). CLI list flags are repeated
instead and are not affected.

## Load

Each load method consumes the builder. A `clap` error, including `--help` and `--version`, comes back as `ConfigulatorError::CLIError`; call `exit()` on it so the program prints the text and exits like any clap program.

### `load()`

Load configuration, applying validation.

Needs `C: Validate`.

### `load_without_validation()`

Load configuration without running validation.

### `load_with_report()`

Load configuration (with validation) alongside the per-field origin
[`Report`](https://docs.rs/configulator-rs/latest/configulator/struct.Report.html).

Needs `C: Validate`. See [`Report`](#report).

### `load_with_matches()`

Load configuration (with validation) and return the parsed clap
matches too, for subcommands and positional args. Turns on the CLI
layer, with `.` as the separator unless
`with_cli_flags` sets one.

Needs `C: Validate` and the `cli` feature.

## Read without loading

### `defaults()`

The config with only defaults applied, using this builder's array
separator. Neither `required` nor [`Validate`](https://docs.rs/configulator-rs/latest/configulator/trait.Validate.html) is checked, like Go's
`Default()`.

### `defaults_only()`

`defaults` with the default `,` array separator.

### `command()`

The clap `Command` that loading parses, with every config flag,
for generating shell completions with `clap_complete`.

### `json_schema()`

Render a JSON Schema (draft-07 subset) for the config type:
types, descriptions, defaults, `required`, and
`additionalProperties: false` unless the struct has
`allow_unknown_fields`. Same output as the Go generator's `-schema`
flag.

### `sample_config()`

Render a commented YAML sample config: every key at its default,
descriptions as comments, secrets redacted. Same output as the Go
generator's `-sample` flag.

To write the same output to files and keep them current, use the [configulator command](command-line.md), which reads your source and needs no build of your program.

## Testing

These need the `testing` feature. Use them in tests so a load reads neither the process environment nor the arguments of the test runner.

### `with_cli_args(Vec<String>)`

Parse these arguments instead of the process arguments. Give them
without the program name.

Pass it, even as `vec![]`, whenever a test turns on `with_cli_flags`. Without it the load parses the arguments of the test binary.

### `with_env_vars(HashMap<String, String>)`

Read environment variables from this map instead of the process
environment.

## FileOptions

````rust
/// Options for loading configuration from a file.
///
/// Users must supply a [`FileLoader`] implementation that knows how to
/// parse the file contents into the config's shadow type.
/// Use [`serde_loader`](crate::serde_loader) for any serde-compatible format.
///
/// New fields may be added in minor releases; construct with a literal
/// spread over [`FileOptions::new`] to stay source-compatible:
///
/// ```rust,ignore
/// FileOptions {
///     paths: vec!["config.yaml".into()],
///     ..FileOptions::new(serde_loader(|s| serde_yaml_ng::from_str(s)))
/// }
/// ```
#[cfg(feature = "file")]
pub struct FileOptions<C: HasShadow> {
    /// Search paths, tried in order; the first readable file wins. A
    /// missing search path is a soft miss; any other read failure is an
    /// error.
    pub paths: Vec<PathBuf>,
    /// If set, this file must exist and parse; `paths` is not searched.
    /// Same for a path given via `--config`.
    pub explicit: Option<PathBuf>,
    /// If true, "no search path matched" is an error. Does not affect
    /// `explicit`, which is always required to exist.
    pub error_if_not_found: bool,
    /// The loader that parses file contents into the config's shadow.
    pub loader: Box<dyn FileLoader<C>>,
    /// The config-file flag name; `None` means `config`.
    pub flag_name: Option<String>,
    /// The config-file flag shorthand; `None` means `c`.
    pub shorthand: Option<char>,
}
````

`FileOptions::new(loader)` sets every field but `loader` to its default: no paths, no explicit file, a missing file is not an error, and the flag is `-c`, `--config`. Build `FileOptions` as a literal that spreads over `FileOptions::new(...)`, as above, so a field added in a later release does not break your build.

### `serde_loader`

Create a `FileLoader` from any serde-compatible deserializer.

Pass a closure that calls the format crate's `from_str`:

```rust
loader: serde_loader(|s| serde_yaml_ng::from_str(s)),
loader: serde_loader(|s| toml::from_str(s)),
loader: serde_loader(|s| serde_json::from_str(s)),
```

### `FileLoader`

Parses file contents into a config's shadow type.

Implement this for full control over a format; for anything
serde-compatible use `serde_loader` instead.

## EnvironmentVariableOptions

```rust
/// Options for loading configuration from environment variables.
///
/// A variable name is `prefix` + the uppercased config names of the path,
/// joined by `separator`, with `-` folded to `_` in name-derived segments
/// only. The prefix is used verbatim (include a trailing separator if you
/// want one) and must be uppercase; the separator must not contain `-`.
/// Both are validated at load time.
#[cfg(feature = "env")]
#[derive(Debug, Clone)]
pub struct EnvironmentVariableOptions {
    /// Put before every variable name as given: `"MYAPP_"` gives
    /// `MYAPP_DATABASE_HOST`.
    pub prefix: String,
    /// Joins nested levels, verbatim. Empty means `"_"`.
    pub separator: String,
}
```

With prefix `MYAPP_` and separator `_`, the key `http.listen-port` reads `MYAPP_HTTP_LISTEN_PORT`. A lowercase prefix, or a separator with `-`, is a `BadEnvOptions` error when the load starts.

## CLIFlagOptions

```rust
/// Options for loading configuration from CLI flags.
#[cfg(feature = "cli")]
#[derive(Debug, Clone)]
pub struct CLIFlagOptions {
    /// Joins nested struct names in flag names: `"."` gives
    /// `--database.host`.
    pub separator: String,
}
```

## Report

Per-field origin report: which layer set each field, and from where.

Paths are dotted config names (`http.host`), with list indices as
`servers[0].addr` and map keys as `labels.team` (quoted when the key
contains `.` or `[`). A field never written by any layer has no entry.

### `origin(path)`

The origin of the value at `path`, if any layer set it.

### `paths()`

Every recorded path, sorted.

### `file()`

The config file that was loaded, even if it set nothing or every
value in it was overridden.

### `Origin` and `Layer`

```rust
/// Where one field's final value came from.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Origin {
    /// The layer that set the value.
    pub layer: Layer,
    /// Layer-specific detail: the file path, the env var name, or the flag.
    pub detail: String,
}
```

```rust
/// The configuration layer a value came from.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Layer {
    /// A `default` attribute (including element defaults inside collections).
    Default,
    /// The config file.
    File,
    /// An environment variable.
    Env,
    /// A CLI flag.
    Cli,
}
```

The `detail` of a default is `default tag`. This program loads one value from each layer and prints the report:

```rust
let (config, report) = Configulator::<ToolConfig>::new()
    .with_file(FileOptions {
        explicit: Some("docs-examples/data/tool.yaml".into()),
        ..FileOptions::new(serde_loader(|s| serde_yaml_ng::from_str(s)))
    })
    .with_environment_variables(EnvironmentVariableOptions {
        prefix: "MYAPP_".into(),
        separator: "_".into(),
    })
    .with_env_vars(HashMap::from([(
        "MYAPP_DB_URL".to_string(),
        "sqlite://env.db".to_string(),
    )]))
    .with_cli_flags(CLIFlagOptions {
        separator: ".".into(),
    })
    .with_cli_args(vec!["--port".into(), "9001".into()])
    .load_with_report()
    .expect("the config loads");
```

```text
config file: docs-examples/data/tool.yaml
db.url = sqlite://env.db (env: MYAPP_DB_URL)
port = 9001 (cli: --port)
```

## Validate

Trait for user-defined config validation.

Implement this on your config struct to add validation logic that runs
after all sources are merged.

The error it returns comes back from `load` as `ConfigulatorError::ValidationError`, with the message after `validation error: `.

## Cargo features

| Feature | Default | Enables |
|---|---|---|
| `cli` | yes | `dep:clap`, `configulator-derive/cli` |
| `env` | yes | `configulator-derive/env` |
| `file` | yes | `dep:serde`, `configulator-derive/file` |
| `num-complex` |  | `dep:num-complex` |
| `testing` |  | `cli` |

`file`, `env` and `cli` are on by default. Turn one off to drop its dependencies; the methods of that layer then do not exist.
<!-- /docgen:include -->
