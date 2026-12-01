<!-- docgen:include repo=rust file=docs/reference/command-line.md level=1 -->
# The configulator command

`configulator`, from the `configulator-cli` crate, prints a JSON Schema, a sample config file, or a Markdown table of every key for a `#[derive(Config)]` struct. It reads the `.rs` files of your crate and does not build or run your program.

## Install

Install the version that matches the `configulator-rs` in your `Cargo.lock`, so the output matches what your program loads:

```text
cargo install configulator-cli --locked --version =0.5.1
```

The pre-commit hooks and the docs workflow do this for you; see [Pre-commit hooks](#pre-commit-hooks).

## Usage

```text
Print a JSON Schema, sample config, or Markdown table for a #[derive(Config)] struct

Usage: configulator [OPTIONS]

Options:
  -t, --type <TYPE>
          Name of the root config struct, such as AppConfig
      --completions <SHELL>
          Print a shell completion script to stdout [possible values: bash, elvish, fish, powershell, zsh]
      --schema
          Print a JSON Schema to stdout
      --sample
          Print a sample config to stdout (see --format)
      --format <FORMAT>
          Sample format: yaml (commented), json, or toml [default: yaml]
      --markdown
          Print a Markdown reference table of every key to stdout
      --env-prefix <ENV_PREFIX>
          Env var prefix in the Markdown table, used as given, such as MYAPP_
      --env-separator <ENV_SEPARATOR>
          Env var separator used in the Markdown table [default: _]
      --flag-separator <FLAG_SEPARATOR>
          Flag separator used in the Markdown table [default: .]
      --markdown-file <MARKDOWN_FILE>
          With --markdown, write the table between the <!-- configulator:begin --> and <!-- configulator:end --> markers in this file instead of stdout
      --sample-file <SAMPLE_FILE>
          With --sample, write the sample to this file instead of stdout
      --check
          With --markdown-file or --sample-file, change nothing and exit 1 if the file is out of date
      --dir <DIR>
          Crate directory to scan for .rs files (target/ is skipped) [default: .]
  -h, --help
          Print help
```

Pick one of `--schema`, `--sample`, `--markdown` or `--completions`. `--type` names the root struct by its name alone, such as `AppConfig`; the command finds it in any `.rs` file under `--dir`, skipping `target/`.

Pass the same `--env-prefix`, `--env-separator` and `--flag-separator` as the options of your program, or the Markdown table shows names your program does not read.

The command rejects the declarations that the derive rejects, with the same messages, so it never documents a struct that does not compile. It also rejects flags that would clash when the program loads: two with one name or shorthand, or one that takes `--config`, `-c`, `--help` or `-h`. A struct with `config_shorthand = ""` has no `--config` to clash with.

## Exit status

| Status | Meaning |
|---|---|
| 0 | The output was printed or written, or `--check` found every file current. |
| 1 | An error, such as a type it cannot find, or `--check` found a file out of date. |
| 2 | The arguments are wrong, such as no `--type`. |

## Examples

Each example runs on this struct, in `docs-examples/src/first_config.rs`:

```rust
use configulator::Config;

#[derive(Config, Debug)]
pub struct AppConfig {
    #[configulator(
        name = "log-level",
        default = "info",
        description = "log level: debug, info, warn or error"
    )]
    pub log_level: String,

    #[configulator(name = "http", nested)]
    pub http: Http,
}

#[derive(Config, Debug)]
pub struct Http {
    #[configulator(
        name = "host",
        default = "localhost",
        description = "address to listen on"
    )]
    pub host: String,

    #[configulator(name = "port", default = "8080", description = "port to listen on")]
    pub port: u16,
}
```

### Print a sample config

```sh
configulator --type AppConfig --sample
```

```text
# Sample configuration
# log level: debug, info, warn or error
log-level: "info"
http:
  # address to listen on
  host: "localhost"
  # port to listen on
  port: 8080
```

Every key is shown at its default, with its description as a comment above it. A key with no default, a `secret`, and every example inside a list, map or `Option` struct is commented out, so the file loads as it is. `--format json` and `--format toml` print the same keys in those formats, with no comments.

### Print a Markdown table

```sh
configulator --type AppConfig --markdown --env-prefix MYAPP_
```

```text
# Configuration

| Key         | Type    | Default     | Environment       | Flag          | Description                           |
|-------------|---------|-------------|-------------------|---------------|---------------------------------------|
| `log-level` | string  | `info`      | `MYAPP_LOG_LEVEL` | `--log-level` | log level: debug, info, warn or error |
| `http.host` | string  | `localhost` | `MYAPP_HTTP_HOST` | `--http.host` | address to listen on                  |
| `http.port` | integer | `8080`      | `MYAPP_HTTP_PORT` | `--http.port` | port to listen on                     |
```

### Print a JSON Schema

```sh
configulator --type AppConfig --schema
```

```text
{
  "$schema": "http://json-schema.org/draft-07/schema#",
  "additionalProperties": false,
  "properties": {
    "http": {
      "additionalProperties": false,
      "properties": {
        "host": {
          "default": "localhost",
          "description": "address to listen on",
          "type": "string"
        },
        "port": {
          "default": 8080,
          "description": "port to listen on",
          "type": "integer"
        }
      },
      "type": "object"
    },
    "log-level": {
      "default": "info",
      "description": "log level: debug, info, warn or error",
      "type": "string"
    }
  },
  "title": "Configuration",
  "type": "object"
}
```

Point an editor at the schema to complete and check the keys of a config file.

### Keep files up to date

`--sample-file` writes the sample to a file. `--markdown-file` writes the table into a Markdown file, between these two lines, and leaves the rest of the file alone:

```markdown
<!-- configulator:begin -->
<!-- configulator:end -->
```

```sh
configulator --type AppConfig --sample --sample-file config.example.yaml
configulator --type AppConfig --markdown --markdown-file README.md --env-prefix MYAPP_
```

Add `--check` to change nothing and exit 1 when a file is out of date. The error, on standard error, gives the command that updates it. Here `docs-examples/data/stale-sample.yaml` is a sample from before `http.port` had a description:

```text
configulator: docs-examples/data/stale-sample.yaml is out of date; run configulator --dir docs-examples --type AppConfig --sample --sample-file docs-examples/data/stale-sample.yaml
```

A Markdown file with no `configulator:begin` line, or with two, is an error. If the Markdown table is in a page that [docgen](https://usa-reddragon.github.io/docgen/) checks, use its `docgen:configulator` marker instead.

### Print a completion script

```sh
configulator --completions bash > /usr/share/bash-completion/completions/configulator
```

The shells are `bash`, `elvish`, `fish`, `powershell` and `zsh`. This completes the `configulator` command itself. For your own program, see [`command()`](builder.md#command).

## Pre-commit hooks

The repository has two hooks for [pre-commit](https://pre-commit.com). Each reads the version of `configulator-rs` from your `Cargo.lock`, installs that version of `configulator-cli` into `~/.cache/configulator-cli/<version>` the first time, and runs it with your args.

```yaml
- id: configulator-markdown
  name: configulator markdown
  description: Render the config reference table into a Markdown file between configulator markers.
  entry: scripts/pre-commit-configulator.sh --markdown
  language: script
  pass_filenames: false
  files: '\.(rs|md)$'
- id: configulator-sample
  name: configulator sample
  description: Write a sample config file, such as config.example.yaml.
  entry: scripts/pre-commit-configulator.sh --sample
  language: script
  pass_filenames: false
  files: '\.(rs|ya?ml)$'
```

A hook that changes a file fails the commit, so you can look at the change. Stage it and commit again.

```text
repos:
  - repo: https://github.com/USA-RedDragon/configulator-rs
    rev: v0.5.1
    hooks:
      - id: configulator-sample
        args: [--type, AppConfig, --sample-file, config.example.yaml]
      - id: configulator-markdown
        args: [--type, AppConfig, --markdown-file, README.md, --env-prefix, MYAPP_]
```
<!-- /docgen:include -->
