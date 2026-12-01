<!-- docgen:include repo=rust file=docs/reference/attributes.md level=1 -->
# Derive attributes

The attributes that `#[derive(Config)]` reads, on fields and on the struct, and the compile errors that a wrong one gives. For the builder that loads the struct, see [Builder methods](builder.md). For the Rust types a field can have, see [Supported types](types.md).

## A struct that uses each attribute

```rust
use std::collections::HashMap;

use configulator::{Config, Duration};

#[derive(Config, Debug)]
pub struct ServerConfig {
    #[configulator(
        name = "listen",
        short = 'l',
        default = "[::]:8080",
        description = "address to listen on"
    )]
    pub listen: String,

    #[configulator(name = "timeout", default = "30s", description = "request timeout")]
    pub timeout: Duration,

    #[configulator(
        name = "admins",
        default = "alice,bob",
        description = "accounts that may change settings"
    )]
    pub admins: Vec<String>,

    #[configulator(name = "token", required, secret, description = "API token")]
    pub token: String,

    #[configulator(name = "db", nested)]
    pub db: Database,

    #[configulator(name = "tls", nested)]
    pub tls: Option<Tls>,

    #[configulator(name = "labels", description = "labels to add to every metric")]
    pub labels: HashMap<String, String>,

    #[configulator(
        name = "debug-addr",
        env = "-",
        flag = "-",
        description = "address of the debug listener, set only in the file"
    )]
    pub debug_addr: Option<String>,
}

#[derive(Config, Debug)]
pub struct Database {
    #[configulator(
        name = "url",
        env = "DSN",
        default = "sqlite://app.db",
        description = "database URL"
    )]
    pub url: String,

    #[configulator(
        name = "pool-size",
        flag = "pool",
        default = "4",
        description = "connections to keep open"
    )]
    pub pool_size: u32,
}

#[derive(Config, Debug)]
pub struct Tls {
    #[configulator(name = "cert", required, description = "certificate file")]
    pub cert: std::path::PathBuf,

    #[configulator(name = "key", required, secret, description = "private key file")]
    pub key: std::path::PathBuf,
}
```

With environment prefix `MYAPP_`, separator `_`, and flag separator `.`, these are its keys:

| Key            | Type           | Default           | Environment          | Flag             | Description                                         |
|----------------|----------------|-------------------|----------------------|------------------|-----------------------------------------------------|
| `listen`       | string         | `[::]:8080`       | `MYAPP_LISTEN`       | `-l`, `--listen` | address to listen on                                |
| `timeout`      | string         | `30s`             | `MYAPP_TIMEOUT`      | `--timeout`      | request timeout                                     |
| `admins`       | list of string | `alice,bob`       | `MYAPP_ADMINS`       | `--admins`       | accounts that may change settings                   |
| `token`        | string         |                   | `MYAPP_TOKEN`        | `--token`        | API token (required) (secret)                       |
| `db.url`       | string         | `sqlite://app.db` | `MYAPP_DB_DSN`       | `--db.url`       | database URL                                        |
| `db.pool-size` | integer        | `4`               | `MYAPP_DB_POOL_SIZE` | `--db.pool`      | connections to keep open                            |
| `tls.cert`     | string         |                   | `MYAPP_TLS_CERT`     | `--tls.cert`     | certificate file (required)                         |
| `tls.key`      | string         |                   | `MYAPP_TLS_KEY`      | `--tls.key`      | private key file (required) (secret)                |
| `labels`       | map of string  |                   | —                    | —                | labels to add to every metric                       |
| `debug-addr`   | string         |                   | —                    | —                | address of the debug listener, set only in the file |

A dash in the Environment or Flag column means no variable or flag reads the key. A map, and a list of structs, are read only from the config file.

## Field attributes

Each field takes one `#[configulator(...)]` attribute. A field with none is loaded with its Rust name as its key, underscores and all, so give each field a `name`.

| Attribute | Value | Meaning |
|---|---|---|
| `name` | string | The key in the file, and the part of the variable and flag name for this level. Use kebab-case, such as `max-connections`. The default is the field name. |
| `default` | string | The value when no layer sets one, parsed like a value from the environment. A list default splits on the array separator, `,` unless [`with_array_separator`](builder.md#with_array_separatorimpl-intostring) sets another. A field with no default starts at its zero value. |
| `description` | string | The help text of the flag, and the Description of the generated table, sample and schema. |
| `nested` | none | The field is a struct that also derives `Config`, or an `Option`, `Vec` or map of one. Its keys go under this field's name. |
| `required` | none | Loading fails with `Required` when no layer sets the field. A default counts as setting it, so give a required field no default. On a nested struct, any key set inside it counts. Inside an `Option` struct, it is checked only when the struct is set. Inside a list or map, it is checked for each element. |
| `secret` | none | The value never shows: not in `print_config()`, error messages, `--help`, or the generated table, sample and schema. |
| `short` | char | The one-letter flag, such as `short = 'p'` for `-p`. |
| `env` | string | Replaces this level's part of the variable name, in uppercase. `env = "-"` gives the field, and every field under it, no variable. |
| `flag` | string | Replaces this level's part of the flag name. `flag = "-"` gives the field, and every field under it, no flag. |

A `short` cannot be `h`, which is `--help`. It cannot be `V` when the command has a version, which is `--version`. It cannot be `c`, which is `--config` when a config file is turned on. Two fields of one struct cannot share a `short`. `c` and a shared `short` in one struct are compile errors. The others, and a `short` shared with a field of another struct, fail when loading starts, with `FlagConflict`.

## Struct attributes

These go on the struct, above or below `#[derive(Config)]`, as `#[configulator(...)]`.

| Attribute | Value | Meaning |
|---|---|---|
| `allow_unknown_fields` | none | A key in the file that the struct does not have is skipped instead of an error. Applies to this struct only, and its schema then allows extra keys. |
| `config_shorthand` | string | The shorthand of the config file flag, when `FileOptions::shorthand` is not `c`. The derive rejects a field `short` equal to it. `""` turns the check off, for a program with no config file. |
| `crate` | path | The path of the configulator crate, when you rename it in `Cargo.toml`, such as `crate = "::my_configulator"`. |

## Compile errors

A wrong attribute or field type stops the build at the field. Each block below is the real error from the compile tests of the derive.

### Two keys that differ only by case or `-` and `_`

```
error: config names "my-name" and "my_name" collide under case and -/_ folding
 --> tests/ui/collision.rs:3:10
  |
3 | #[derive(Config)]
  |          ^^^^^^
  |
  = note: this error originates in the derive macro `Config` (in Nightly builds, run with -Z macro-backtrace for more info)
```

Rename one of them. Keys must stay distinct when the variable name uppercases them and folds `-` to `_`.

### An empty default

```
error: empty default; remove it, the field's zero value is used without a default
 --> tests/ui/empty-default.rs:5:45
  |
5 |     #[configulator(name = "user", default = "")]
  |                                             ^^
```

### A default on a nested struct

```
error: `default` is only supported on scalar and Vec-of-scalar fields
  --> tests/ui/default-on-nested.rs:11:5
   |
11 | /     #[configulator(name = "sub", nested, default = "nope")]
12 | |     sub: Sub,
   | |____________^
```

Put the defaults on the fields of the nested struct.

### `short = 'c'`

```
error: short = 'c' is the --config shorthand; pick another, or set #[configulator(config_shorthand = "...")] to the shorthand FileOptions uses ("" if the app has no config file)
 --> tests/ui/short-config.rs:6:5
  |
6 |     concurrency: u32,
  |     ^^^^^^^^^^^
```

### Two fields with one `short`

```
error: short = 'p' is already used by field "listen"
 --> tests/ui/short-duplicate.rs:9:5
  |
9 |     peer: u16,
  |     ^^^^
```

### A `short` of more than one character

```
error: `short` must be one character, such as short = 'p'
 --> tests/ui/short-multichar.rs:5:40
  |
5 |     #[configulator(name = "x", short = "xy")]
  |                                        ^^^^
```

### `env` or `flag` on a collection

```
error: `env = "..."` opt-in on a collection: collections are read only from files
 --> tests/ui/env-optin-collection.rs:5:5
  |
5 | /     #[configulator(name = "labels", env = "LABELS")]
6 | |     labels: std::collections::HashMap<String, String>,
  | |_____________________________________________________^
```

`flag = "..."` gives the same error. Only `env = "-"` and `flag = "-"` are allowed on a collection.

### `nested` on a scalar

```
error: `nested` cannot be applied to bool
 --> tests/ui/nested-on-bool.rs:5:5
  |
5 | /     #[configulator(name = "x", nested)]
6 | |     x: bool,
  | |___________^
```

### `Option` of a collection, or of an `Option`

```
error: Option of a collection is not supported; use an empty collection instead
 --> tests/ui/option-collection.rs:5:5
  |
5 | /     #[configulator(name = "x")]
6 | |     x: Option<Vec<u16>>,
  | |_______________________^
```

```
error: Option<Option<T>> config fields are not supported
 --> tests/ui/option-option.rs:5:5
  |
5 | /     #[configulator(name = "x")]
6 | |     x: Option<Option<u16>>,
  | |__________________________^
```

### A generic struct

```
error: Config cannot be derived for generic structs
 --> tests/ui/generic-struct.rs:4:15
  |
4 | struct Generic<T: std::str::FromStr + Default> {
  |               ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
```

### A struct field without `nested`

A field whose type is a struct that derives `Config`, without `nested`, is read as a scalar, and the build fails with ``the trait bound `Inner: FromStr` is not satisfied``, where `Inner` is the struct. Add `nested` to the field.
<!-- /docgen:include -->
