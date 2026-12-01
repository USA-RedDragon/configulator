# Names of keys, variables and flags

One name on each config field gives it a name in all three outside layers. A nested field joins the names of its parents.

| Layer | Name of `http.listen-port` |
|---|---|
| File | `http:` then `listen-port:` |
| Environment, with prefix `MYAPP_` | `MYAPP_HTTP_LISTEN_PORT` |
| Flag | `--http.listen-port` |

## Keys

The key is the name that the field declares, in kebab case, such as `listen-port`. A field that declares no name gets a fallback name, which depends on the language.

## Environment variables

A variable name is the prefix, then the name of each level in upper case with `-` turned into `_`, joined by the separator:

- The prefix is used as written and must be upper case. It can be empty, which gives names such as `LOG_LEVEL`.
- The separator defaults to `_`. It must not contain `-`. An empty separator means `_`.
- A prefix or separator that cannot form a valid name is a typed error when the config loads. It is never a silent misconstruction.
- A field can replace its own part of the name, or opt out of the environment layer.

Set the prefix and separator explicitly in new code, so that a later change of a default cannot change the names your deployments use.

## Flags

A flag name joins the levels with `.` by default, as in `--http.port`. A field can replace its part of the name, or opt out of the flags, and the separator is an option of the flag binding. A field can also have a one-letter shorthand, when the flag parser supports shorthands. The shorthand of the config file flag and the help flag are reserved, and, when the program has a version, so is the version flag.

## Seeing the names

The generator prints a table of every key with its environment variable and flag, using the prefix and separators that you pass. Pass the values that the program uses, or the table shows the wrong names. See [Generate docs and a sample config](../guides/generate-docs.md).

## Go

In Go, the key is the `name:"key"` tag. A field with no `name` tag falls back to the name of its `json` or `yaml` tag, and a field with no name at all is skipped and the generator warns. `env:"NAME"` and `flag:"name"` replace one level, and `-` skips the layer. `short:"p"` is a pflag shorthand. The standard library `flag` package has no shorthands, and `-h` and `-c` are rejected for `short`.

The environment layer takes its prefix and separator from `EnvironmentVariableOptions`:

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

Before v2.4.0 the default separator was `__`. Set `Separator: "__"` to keep names from earlier versions. A bad prefix or separator is a `BadEnvOptionsError`.

The flag separator is an option of the flag package:

<!-- docgen:code file=v2/flags/pflag/bind.go symbol=Options -->
```go
type Options struct {
	// Separator joins nested levels in flag names. Default "." (--http.port).
	Separator string
}
```
<!-- /docgen:code -->

This table comes from the example config of the repository, with the prefix `MYAPP_`:

<!-- docgen:configulator pkg=internal/exampleconfig type=Config env=MYAPP_ -->
| Key         | Type    | Default     | Environment       | Flag          | Description                      |
|-------------|---------|-------------|-------------------|---------------|----------------------------------|
| `log-level` | string  | `info`      | `MYAPP_LOG_LEVEL` | `--log-level` | log level                        |
| `timeout`   | string  | `30s`       | `MYAPP_TIMEOUT`   | `--timeout`   | request timeout                  |
| `http.host` | string  | `localhost` | `MYAPP_HTTP_HOST` | `--http.host` | listen address                   |
| `http.port` | integer | `8080`      | `MYAPP_HTTP_PORT` | `--http.port` | listen port                      |
| `db.url`    | string  |             | `MYAPP_DB_URL`    | `--db.url`    | database URL (required) (secret) |
<!-- /docgen:configulator -->

See [Struct tags](../reference/go/struct-tags.md) and [Options](../reference/go/options.md).

<!-- docgen:include repo=rust file=docs/concepts/naming.md section=Rust level=2 -->
## Rust

### Names come from the `name` attribute

A field takes its key from `name = "..."`. Nested structs join the names of their parents. This struct has one field of each kind:

```rust
#[derive(Config, Debug)]
pub struct Names {
    #[configulator(name = "log-level", default = "info", description = "log level")]
    pub log_level: String,

    #[configulator(default = "10", description = "connection limit")]
    pub max_conns: u32,

    #[configulator(name = "http", nested)]
    pub http: NamesHttp,

    #[configulator(name = "cache", env = "CACHE_SERVER", flag = "cache-server", nested)]
    pub cache: NamesCache,
}
```

```rust
#[derive(Config, Debug)]
pub struct NamesHttp {
    #[configulator(
        name = "listen-port",
        short = 'p',
        default = "8080",
        description = "port to listen on"
    )]
    pub listen_port: u16,
}
```

```rust
#[derive(Config, Debug)]
pub struct NamesCache {
    #[configulator(
        name = "addr",
        default = "localhost:6379",
        description = "cache address"
    )]
    pub addr: String,
}
```

The table comes from the source, with the prefix `MYAPP_`:

| Key                | Type    | Default          | Environment               | Flag                       | Description       |
|--------------------|---------|------------------|---------------------------|----------------------------|-------------------|
| `log-level`        | string  | `info`           | `MYAPP_LOG_LEVEL`         | `--log-level`              | log level         |
| `max_conns`        | integer | `10`             | `MYAPP_MAX_CONNS`         | `--max_conns`              | connection limit  |
| `http.listen-port` | integer | `8080`           | `MYAPP_HTTP_LISTEN_PORT`  | `-p`, `--http.listen-port` | port to listen on |
| `cache.addr`       | string  | `localhost:6379` | `MYAPP_CACHE_SERVER_ADDR` | `--cache-server.addr`      | cache address     |

- `log-level` and `http.listen-port` have a key, a variable and a flag built from their names. The variable is the prefix, then each level in upper case with `-` turned into `_`.
- `max_conns` has no `name`, so Rust uses the field name as written. The key is `max_conns`, with the underscore, and so is the flag. The variable is `MYAPP_MAX_CONNS`. Give every field a `name` so the key does not depend on how you spell the field.
- `env = "CACHE_SERVER"` replaces the `CACHE` level of the variable name, and `flag = "cache-server"` replaces it in the flag name. The file key stays `cache.addr`.
- `short = 'p'` adds `-p` as a shorthand for `--http.listen-port`. A shorthand is a single character.

To check the names by running the code, load with the matching environment and arguments and print the origin of each key. The origin of a key from the environment is the variable name, and the origin of a key from a flag is the long flag:

```rust
let (_, report) = Configulator::<Names>::new()
    .with_environment_variables(EnvironmentVariableOptions {
        prefix: "MYAPP_".into(),
        separator: "_".into(),
    })
    .with_env_vars(HashMap::from([
        ("MYAPP_MAX_CONNS".to_string(), "20".to_string()),
        (
            "MYAPP_CACHE_SERVER_ADDR".to_string(),
            "cache.example.com:6379".to_string(),
        ),
    ]))
    .with_cli_flags(flags())
    .with_cli_args(vec!["-p".into(), "9000".into()])
    .load_with_report()
    .expect("the config loads");
```

```text
cache.addr: MYAPP_CACHE_SERVER_ADDR
http.listen-port: --http.listen-port
log-level: default tag
max_conns: MYAPP_MAX_CONNS
```

The `Report` is described in [Builder methods](../reference/rust/builder.md). The attributes are in [Derive attributes](../reference/rust/attributes.md).

### The prefix, the separators and the flag name

`EnvironmentVariableOptions` takes the prefix and the separator, and `CLIFlagOptions` takes the flag separator. A lowercase prefix or a separator with `-` is a `BadEnvOptions` error at load. The prefix is used as given, so write the trailing separator yourself: `MYAPP_` and not `MYAPP`. Set both options in new code, even where the default is what you want. An empty separator means `_`. See [Errors](../reference/rust/errors.md) for the messages.

### Reserved shorthands

The config file flag is `--config` with the shorthand `-c`. Clap adds `-h` for help, and adds `-V` when the command has a version. These three are not free for fields:

- `short = 'c'` is a compile error. The error is in [Derive attributes](../reference/rust/attributes.md). If the file layer uses another shorthand, set `FileOptions::shorthand`, and set `config_shorthand` on the struct to tell the derive.
- `short = 'h'` is a `FlagConflict` at load:

```text
flag "host": shorthand "h" is already used by flag "help"
```

- `short = 'V'` is a `FlagConflict` at load when the command passed to `with_cli_command` has a version:

```text
flag "verbose": shorthand "V" is already used by flag "version"
```

### Related

- [Derive attributes](../reference/rust/attributes.md) lists `name`, `env`, `flag` and `short`.
- [Command line](../reference/rust/command-line.md) covers the `configulator` command that prints the same table for any struct.
<!-- /docgen:include -->
