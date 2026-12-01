# Types

The generator accepts a fixed set of field types and writes loading code for each. This page explains how the types are grouped.

## Leaves, composites and collections

- A leaf is a field decoded from a single scalar value: a string, a number, a boolean, a duration, an address, a path. Every layer can set a leaf.
- A composite is a nested struct. It has no value of its own. Its fields are leaves, composites or collections, and their names join with the name of the struct.
- A collection is a map or a list of structs. A file can set a collection, and the environment layer and the flags cannot. The environment layer and the flags skip a collection, and an environment or flag name on a collection is an error.

## Optional fields

An optional field stays unset until a layer sets it, so a program can tell unset from zero. An optional struct is allocated when a layer sets one of its fields, and a required field inside it is checked only when the struct exists. See [Require a setting](../guides/required-settings.md).

## Lists

A list of scalars loads from a file as a list, and from the environment and from defaults as a comma separated string. The separator of the environment and the defaults is configurable. A list from a higher layer replaces the lower list. It never appends. How a flag takes a list depends on the flag parser: see the capability table of the [spec](spec.md).

## Types that parse text

A type that can parse itself from text can be a leaf, such as an IP address, and so can types of your own. The generator cannot run that parsing code, so it parses such a default when the config loads. See [Use your own types](../guides/custom-types.md).

## Go

In Go, an optional field is a pointer: `*string`, `*time.Duration` and `*Listener` all work. A type that parses text has an `UnmarshalText` method, such as `netip.Addr` or `net.IP`. `opaque:"true"` makes a named scalar such as `type Level int` use `UnmarshalText`. Lists on the pflag adapter split on commas and can be repeated. Generic config types are a generator error. The table of every type is in [Supported types](../reference/go/types.md).

<!-- docgen:include repo=rust file=docs/concepts/types.md section=Rust level=2 -->
## Rust

### One struct with each kind

`Gateway` has leaves, a composite, a collection and an `Option`:

```rust
#[derive(Config, Debug)]
pub struct Gateway {
    #[configulator(name = "bind", default = "::1", description = "address to bind")]
    pub bind: IpAddr,

    #[configulator(name = "ports", default = "80,443", description = "listen ports")]
    pub ports: Vec<u16>,

    #[configulator(name = "retries", description = "retry count, unset by default")]
    pub retries: Option<u32>,

    #[configulator(name = "db", nested)]
    pub db: ServiceDb,

    #[configulator(name = "peers", nested)]
    pub peers: Vec<ServicePeer>,
}
```

```rust
#[derive(Config, Debug)]
pub struct ServiceDb {
    #[configulator(
        name = "url",
        default = "postgres://db.example.com/app",
        description = "database URL"
    )]
    pub url: String,
}
```

```rust
#[derive(Config, Debug)]
pub struct ServicePeer {
    #[configulator(name = "name", description = "peer name")]
    pub name: String,
}
```

- `bind` is a leaf. Any type with `FromStr` is a leaf, and a file value reaches it as a string. `ports` is a `Vec` of a leaf, and `retries` is an `Option` of a leaf.
- `db` is a composite. The `nested` attribute marks a field whose type derives `Config`. Its keys are `db.url` in a file as a nested `url` key, `MYAPP_DB_URL` in the environment and `--db.url` as a flag.
- `peers` is a collection: a `Vec` of nested structs. A file sets it. The environment and the flags skip it, and `env` or `flag` on it is a compile error. A `HashMap` or `BTreeMap` of nested structs works the same way.

### Optional fields

`retries` is `None` until a layer sets it, so the program can tell unset from zero. An `Option<Struct>` is `Some` when a layer sets one of its fields, and a required field inside it is checked only then. `Option<Option<T>>` and an `Option` of a collection are compile errors. See [Require a setting](https://github.com/USA-RedDragon/configulator-rs/blob/16bfa9d0a2185e20563a9b0562b45a9500d67bb4/docs/guides/required-settings.md).

### Text types

A leaf is any type with `FromStr`, so your own types and types from other crates work. The default of such a field is parsed at every load. See [Use your own types](https://github.com/USA-RedDragon/configulator-rs/blob/16bfa9d0a2185e20563a9b0562b45a9500d67bb4/docs/guides/custom-types.md).

The full list of types, with their file, env and flag forms, is in [Supported types](../reference/rust/types.md).
<!-- /docgen:include -->
