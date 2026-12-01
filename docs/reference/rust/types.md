<!-- docgen:include repo=rust file=docs/reference/types.md level=1 -->
# Supported types

The Rust types a config field can have, where each can be set from, and how it shows in the generated docs.

## Every kind of field

This struct has one field of each kind:

```rust
#[derive(Config, Debug)]
pub struct Everything {
    #[configulator(name = "name", default = "web")]
    pub name: String,

    #[configulator(name = "workers", default = "4")]
    pub workers: u8,

    #[configulator(name = "offset", default = "-3")]
    pub offset: i64,

    #[configulator(name = "ratio", default = "0.25")]
    pub ratio: f64,

    #[configulator(name = "debug", default = "t")]
    pub debug: bool,

    #[configulator(name = "dir", default = "/var/lib/web")]
    pub dir: PathBuf,

    #[configulator(name = "bind", default = "::1")]
    pub bind: IpAddr,

    #[configulator(name = "timeout", default = "1m30s")]
    pub timeout: Duration,

    #[configulator(name = "gain", default = "1+2i")]
    pub gain: Complex64,

    #[configulator(name = "retries")]
    pub retries: Option<u32>,

    #[configulator(name = "ports", default = "80,443")]
    pub ports: Vec<u16>,

    #[configulator(name = "limits")]
    pub limits: BTreeMap<String, u32>,

    #[configulator(name = "upstream", nested)]
    pub upstream: Upstream,

    #[configulator(name = "tls", nested)]
    pub tls: Option<TlsFiles>,

    #[configulator(name = "backends", nested)]
    pub backends: Vec<Upstream>,

    #[configulator(name = "zones", nested)]
    pub zones: HashMap<String, Upstream>,
}
```

Its keys, with the type the generated table and schema give each one:

| Key                  | Type            | Default            | Environment       | Flag                | Description |
|----------------------|-----------------|--------------------|-------------------|---------------------|-------------|
| `name`               | string          | `web`              | `NAME`            | `--name`            |             |
| `workers`            | integer         | `4`                | `WORKERS`         | `--workers`         |             |
| `offset`             | integer         | `-3`               | `OFFSET`          | `--offset`          |             |
| `ratio`              | number          | `0.25`             | `RATIO`           | `--ratio`           |             |
| `debug`              | boolean         | `true`             | `DEBUG`           | `--debug`           |             |
| `dir`                | string          | `/var/lib/web`     | `DIR`             | `--dir`             |             |
| `bind`               | string          | `::1`              | `BIND`            | `--bind`            |             |
| `timeout`            | string          | `1m30s`            | `TIMEOUT`         | `--timeout`         |             |
| `gain`               | string          | `1+2i`             | `GAIN`            | `--gain`            |             |
| `retries`            | integer         |                    | `RETRIES`         | `--retries`         |             |
| `ports`              | list of integer | `80,443`           | `PORTS`           | `--ports`           |             |
| `limits`             | map of integer  |                    | —                 | —                   |             |
| `upstream.url`       | string          | `http://localhost` | `UPSTREAM_URL`    | `--upstream.url`    |             |
| `upstream.weight`    | integer         | `1`                | `UPSTREAM_WEIGHT` | `--upstream.weight` |             |
| `tls.cert`           | string          |                    | `TLS_CERT`        | `--tls.cert`        |             |
| `backends`           | list of objects |                    | —                 | —                   |             |
| `backends[].url`     | string          | `http://localhost` | —                 | —                   |             |
| `backends[].weight`  | integer         | `1`                | —                 | —                   |             |
| `zones`              | map of objects  |                    | —                 | —                   |             |
| `zones.<key>.url`    | string          | `http://localhost` | —                 | —                   |             |
| `zones.<key>.weight` | integer         | `1`                | —                 | —                   |             |

It loads this file, which sets the collections and the `Option` struct, and leaves the other keys at their defaults:

```yaml
limits:
  requests: 100
tls:
  cert: /etc/web/cert.pem
backends:
  - url: http://10.0.0.1
  - url: http://10.0.0.2
    weight: 3
zones:
  east:
    url: http://east.example.com
```

```text
name = web
workers = 4
offset = -3
ratio = 0.25
debug = true
dir = /var/lib/web
bind = ::1
timeout = 1m30s
gain = (1+2i)
retries = <unset>
ports = [80 443]
limits = map[requests:100]
upstream.url = http://localhost
upstream.weight = 1
tls.cert = /etc/web/cert.pem
backends = [{http://10.0.0.1 1} {http://10.0.0.2 3}]
zones = map[east:{http://east.example.com 1}]
```

## Scalars

| Rust type | Table type | Notes |
|---|---|---|
| `String` | string | |
| `i8` to `i64`, `u8` to `u64`, `isize`, `usize` | integer | A file value must be a number, not a string. |
| `f32`, `f64` | number | |
| `bool` | boolean | From the environment, a flag or a default: `1`, `t`, `T`, `TRUE`, `true`, `True`, `0`, `f`, `F`, `FALSE`, `false`, `False`. A file value must be a YAML, TOML or JSON boolean. A flag takes its value only with `=`. |
| `PathBuf` | string | Completes as a path in shell completions. |
| `configulator::Duration` | string | Go duration text, such as `300ms`, `1m30s` or `1.5h`. The units are `ns`, `us`, `µs`, `ms`, `s`, `m` and `h`. A negative duration is an error. |
| `configulator::Complex64`, `Complex128` | string | Go complex text, such as `3`, `2i`, `1+2i` or `(1-2.5i)`. The `num-complex` feature adds conversions to and from `num_complex::Complex`. |
| Any other type with `FromStr` | string | Such as `IpAddr`, `SocketAddr`, or your own type. See [Your own types](#your-own-types). |

## Optional values

`Option<T>` of a scalar, or of a `nested` struct, stays `None` until a layer sets it. `null` in a file counts as not set.

An `Option` struct is set when any key inside it is set. Its defaults then apply, and its `required` fields are checked. When nothing sets it, it stays `None` and its `required` fields are not checked.

## Lists and maps

| Rust type | Set from | Notes |
|---|---|---|
| `Vec<T>` of a scalar | every layer | From the environment and a default, the value splits on the array separator, `,` unless set with `with_array_separator`, with no trimming. `""` is an empty list. A flag repeats: `--ports 80 --ports 443`. |
| `Vec<T>` of a `nested` struct | file | The defaults of the struct apply to each element. |
| `HashMap` or `BTreeMap` of `String` to a scalar | file | |
| `HashMap` or `BTreeMap` of `String` to a `nested` struct | file | The defaults of the struct apply to each value. |

A list or map set by a file, an environment variable or a flag replaces the one from the layer below; elements are not merged. A collection cannot be wrapped in `Option`; an empty collection means not set.

## Nested structs

A field marked `nested` holds another struct that derives `Config`. Its keys go under the field's name in the file (`upstream.url`), the variable name (`UPSTREAM_URL`) and the flag (`--upstream.url`). A struct can nest to any depth, but cannot contain itself.

## Your own types

Any type with `FromStr` and `Default` can be a field. It needs no `Deserialize`: in a file, its value is a string, such as `level: debug` or `id: "7"`, and goes through `from_str` like a value from the environment. A number or boolean in the file is a `DecodeError`. The error of `from_str` becomes the end of the `ParseError` message.

```rust
#[derive(Debug, Clone, Copy, PartialEq, Eq, Default)]
pub enum Level {
    Debug,
    #[default]
    Info,
    Warn,
}
```

```rust
impl FromStr for Level {
    type Err = String;

    fn from_str(s: &str) -> Result<Self, Self::Err> {
        match s.to_ascii_lowercase().as_str() {
            "debug" => Ok(Self::Debug),
            "info" => Ok(Self::Info),
            "warn" => Ok(Self::Warn),
            other => Err(format!(
                "unknown level {other:?}, expected debug, info or warn"
            )),
        }
    }
}
```

For `print_config()` to show the value, give the type `Display` or `Debug`. A type with neither prints as `(no Debug impl)`.
<!-- /docgen:include -->
