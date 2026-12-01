# Install

In this step you add configulator to your project.

## What you add

configulator has two parts. The library loads the config: it reads the defaults, the file, the environment variables and the flags, merges them and validates the result. The generator reads your config struct and writes the code that connects the struct to those layers, so nothing inspects types at run time.

Both parts have the same version, and you pin that version in the project, so a build, a pre-commit hook and CI all use the same generator.

Each format needs a decoder. How you choose one, and whether JSON is built in, depends on the language.

The steps for your language follow.

## Go

### Requirements

configulator v2 needs Go <!-- docgen:gomod field=go file=v2/go.mod -->`1.27`<!-- /docgen:gomod --> or later. The generator and the library have the same version.

### Add the library and the generator

In your module, run:

```sh
go get github.com/USA-RedDragon/configulator/v2
go get -tool github.com/USA-RedDragon/configulator/v2/cmd/configulator
```

The first command adds the library. The second records the generator as a tool in your `go.mod`, so `go tool configulator` runs the version that matches the library. Pre-commit hooks and CI that run `go tool configulator` use the same version too.

To pin a release, add `@` and a version to each path, such as <!-- docgen:text text="`@{configulator}`" -->`@v2.6.0`<!-- /docgen:text -->.

The module path of the library is <!-- docgen:gomod field=module file=v2/go.mod -->`github.com/USA-RedDragon/configulator/v2`<!-- /docgen:gomod -->. The module at the root of the repository, with no `/v2`, is v1. It uses reflection and gets bug fixes only, so new code should use v2.

### Add a decoder for your file format

JSON files work with no extra library. YAML and TOML files need a decoder that you register, so add the library you prefer. The examples on this site use:

```sh
go get github.com/goccy/go-yaml
go get github.com/pelletier/go-toml/v2
```

See [Load a config file](../guides/load-a-config-file.md) and [Use JSON, YAML or TOML files](../guides/file-formats.md).

### Check the generator

Print its usage to confirm that the tool runs:

```sh
go tool configulator -h
```

The flags are listed in [The configulator command](../reference/go/command-line.md).

### Next

[Your first config](02-first-config.md) writes a config struct, generates the loader and runs it.

<!-- docgen:include repo=rust file=docs/start/01-install.md section=Rust level=2 -->
## Rust

### Add the crates

The crate is `configulator-rs` and the import path is `configulator`. Pin an exact version. The pre-commit hooks and the CI workflow read that version from `Cargo.lock` and install the `configulator-cli` that matches it, so a range would let the two drift apart.

```text
cargo add configulator-rs@=0.5.1 serde_yaml_ng clap
cargo add --dev configulator-rs@=0.5.1 --features testing
```

- `serde_yaml_ng` reads YAML config files. Any serde format works through [`serde_loader`](../reference/rust/builder.md), so use `toml` or `serde_json` for those formats.
- `clap` is the command-line parser. You need it in your own `Cargo.toml` only when you build a `clap::Command` for `with_cli_command`.
- The `testing` feature adds `with_env_vars` and `with_cli_args`, which let a test load a config without touching the process environment or arguments. Turn it on for tests only.

The minimum supported Rust version is `1.85`.

### Cargo features

| Feature | Default | Enables |
|---|---|---|
| `cli` | yes | `dep:clap`, `configulator-derive/cli` |
| `env` | yes | `configulator-derive/env` |
| `file` | yes | `dep:serde`, `configulator-derive/file` |
| `num-complex` |  | `dep:num-complex` |
| `testing` |  | `cli` |

`file`, `env` and `cli` are on by default. Turn off a layer you do not use with `default-features = false` and list the layers you keep. A method of a layer that is off does not exist, so a program that calls it stops compiling.

### Install the generator

`configulator-cli` installs the `configulator` binary. It reads your source and does not build it. Install the same version as the library:

```text
cargo install configulator-cli --locked --version =0.5.1
```

In your own project, use the version that `Cargo.lock` has for `configulator-rs`. The pre-commit hooks do this for you, as [Check docs in CI and pre-commit](https://github.com/USA-RedDragon/configulator-rs/blob/16bfa9d0a2185e20563a9b0562b45a9500d67bb4/docs/guides/check-docs-in-ci.md) shows.

### Related pages

- [Your first config](https://github.com/USA-RedDragon/configulator-rs/blob/16bfa9d0a2185e20563a9b0562b45a9500d67bb4/docs/start/02-first-config.md)
- [Generated docs](https://github.com/USA-RedDragon/configulator-rs/blob/16bfa9d0a2185e20563a9b0562b45a9500d67bb4/docs/start/03-generated-docs.md)
- [The configulator command](../reference/rust/command-line.md)
<!-- /docgen:include -->
