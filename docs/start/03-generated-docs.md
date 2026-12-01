# Generated docs

In this step you generate a table of the options for your README and a sample config file from the struct of the previous step, then make CI fail when either goes stale.

## What you generate

The same struct that gives you the loader also gives you the documentation of the config:

- A table of every option with its key, type, default, environment variable, flag and description. The generator writes it between two marker comments in your README.
- A sample config file with the descriptions as comments. A required secret is commented out.
- A check mode that changes nothing and fails when either file is out of date, so CI catches a struct change that skipped the docs.

Pass the same prefix and separators to the generator that the program uses, or the table shows the wrong names. See [Generate docs and a sample config](../guides/generate-docs.md) and [Check docs in CI and pre-commit](../guides/check-docs-in-ci.md).

## Go

The files below are in `v2/examples/guides/firstconfig`.

### Put markers in the README

The generator writes the table between two comments. Put them where the table goes:

```text
## Configuration

<!-- configulator:begin -->
<!-- configulator:end -->
```

### Generate

The `go:generate` lines of the struct file write the table and the sample:

<!-- docgen:code file=v2/examples/guides/firstconfig/main.go region=generate -->
```go
//go:generate go tool configulator -type Config
//go:generate go tool configulator -type Config -markdown -markdown-file README.md -env-prefix MYAPP_
//go:generate go tool configulator -type Config -sample -sample-file config.example.yaml
```
<!-- /docgen:code -->

After `go generate ./...`, the README holds:

<!-- docgen:code file=v2/examples/guides/firstconfig/README.md -->
```
# firstconfig

## Configuration

<!-- configulator:begin -->

| Key         | Type    | Default     | Environment       | Flag                | Description                           |
|-------------|---------|-------------|-------------------|---------------------|---------------------------------------|
| `log-level` | string  | `info`      | `MYAPP_LOG_LEVEL` | `--log-level`       | log level: debug, info, warn or error |
| `timeout`   | string  | `30s`       | `MYAPP_TIMEOUT`   | `--timeout`         | request timeout                       |
| `http.host` | string  | `localhost` | `MYAPP_HTTP_HOST` | `--http.host`       | listen address                        |
| `http.port` | integer | `8080`      | `MYAPP_HTTP_PORT` | `-p`, `--http.port` | listen port                           |
| `db.url`    | string  |             | `MYAPP_DB_URL`    | `--db.url`          | database URL (required) (secret)      |

<!-- configulator:end -->
```
<!-- /docgen:code -->

Each row has the key, its type and default, the environment variable and flag names, and the description from the tag. A `required` or `secret` field is marked in the description, and the default of a secret field is left out.

The table uses the prefix that you pass with `-env-prefix`, so pass the same prefix that the program gives to `WithEnvironmentVariables`. `-env-separator` and `-flag-separator` do the same for the separators.

The sample config comes from the same struct:

<!-- docgen:code file=v2/examples/guides/firstconfig/config.example.yaml -->
```yaml
# Sample configuration
# log level: debug, info, warn or error
log-level: "info"
# request timeout
timeout: "30s"
http:
  # listen address
  host: "localhost"
  # listen port
  port: 8080
db:
  # database URL
  # url: "(secret)"
```
<!-- /docgen:code -->

A required secret is commented out, so a copy of the sample fails with `db.url: required but not set by any layer` until you supply a value.

To print instead of write, leave out the file flag. This is the sample as JSON:

<!-- docgen:output exec="cd v2/examples/guides/firstconfig && go tool configulator -type Config -sample -format json" -->
```text
{
  "log-level": "info",
  "timeout": "30s",
  "http": {
    "host": "localhost",
    "port": 8080
  },
  "db": {}
}
```
<!-- /docgen:output -->

### Check in CI

`-check` changes nothing. It exits 1 when a file is out of date, and 0 when it is current:

<!-- docgen:output exec="cd v2/examples/guides/firstconfig && go tool configulator -type Config -markdown -markdown-file README.md -env-prefix MYAPP_ -check; echo \"exit status $?\"" -->
```text
exit status 0
```
<!-- /docgen:output -->

A step like this one in a GitHub Actions workflow fails the build when the README is stale:

```yaml
- name: Check the generated docs
  run: |
    go tool configulator -type Config -markdown -markdown-file README.md -env-prefix MYAPP_ -check
    go tool configulator -type Config -sample -sample-file config.example.yaml -check
```

[Check docs in CI and pre-commit](../guides/check-docs-in-ci.md) covers the pre-commit hooks and the reusable workflow that commits the update for you, and [Generate docs and a sample config](../guides/generate-docs.md) covers the other formats.

### Where you are

You have a struct, a generated loader, a layered config with a report, and docs that CI keeps current. The [guides](../guides/load-a-config-file.md) cover one task each, and the [concepts](../concepts/layers.md) explain the rules.

<!-- docgen:include repo=rust file=docs/start/03-generated-docs.md section=Rust level=2 -->
## Rust

### Add the markers to the README

`configulator-cli` writes the table between the two marker lines and leaves the rest of the README alone. Put these two lines where the table should go:

```markdown
## Configuration

<!-- configulator:begin -->
<!-- configulator:end -->
```

The command reads Rust source and does not build it. Install it first, as [Install](https://github.com/USA-RedDragon/configulator-rs/blob/16bfa9d0a2185e20563a9b0562b45a9500d67bb4/docs/start/01-install.md) shows.

### Generate the table and the sample

Pass the name of the root struct, the environment prefix that the program uses, and the files to write. `--dir` is the directory to scan for `.rs` files. It defaults to the current directory, and `target/` is skipped:

```sh
configulator --type GendocsConfig --markdown --markdown-file README.md --env-prefix MYAPP_
configulator --type GendocsConfig --sample --sample-file config.example.yaml
```

The first command replaces everything between the markers with the table. The second writes the whole sample file. Each run prints a line for a file that it changed and nothing for a file that was already current. The README in the sample app after the run:

```
# myapp

A small service that loads its configuration from defaults, a YAML file and `MYAPP_` environment variables.

## Configuration

<!-- configulator:begin -->

| Key         | Type           | Default     | Environment       | Flag          | Description                           |
|-------------|----------------|-------------|-------------------|---------------|---------------------------------------|
| `log-level` | string         | `info`      | `MYAPP_LOG_LEVEL` | `--log-level` | log level: debug, info, warn or error |
| `timeout`   | string         | `30s`       | `MYAPP_TIMEOUT`   | `--timeout`   | request timeout                       |
| `http.host` | string         | `localhost` | `MYAPP_HTTP_HOST` | `--http.host` | listen address                        |
| `http.port` | integer        | `8080`      | `MYAPP_HTTP_PORT` | `--http.port` | listen port                           |
| `db.url`    | string         |             | `MYAPP_DB_URL`    | `--db.url`    | database URL (required) (secret)      |
| `admins`    | list of string | `alice,bob` | `MYAPP_ADMINS`    | `--admins`    | users with admin rights               |

<!-- configulator:end -->

Copy `config.example.yaml` to `config.yaml` and edit it.
```

The sample file next to it. The required secret `db.url` is commented out, so a copy of the sample stops with a required-field error until you set the value:

```yaml
# Sample configuration
# log level: debug, info, warn or error
log-level: "info"
# request timeout
timeout: "30s"
http:
  # listen address
  host: "localhost"
  # listen port
  port: 8080
db:
  # database URL
  # url: "(secret)"
# users with admin rights
admins: ["alice", "bob"]
```

The struct behind both:

```rust
#[derive(Config, Debug)]
pub struct GendocsConfig {
    #[configulator(
        name = "log-level",
        default = "info",
        description = "log level: debug, info, warn or error"
    )]
    pub log_level: String,

    #[configulator(name = "timeout", default = "30s", description = "request timeout")]
    pub timeout: Duration,

    #[configulator(name = "http", nested)]
    pub http: GendocsHttp,

    #[configulator(name = "db", nested)]
    pub db: GendocsDb,

    #[configulator(
        name = "admins",
        default = "alice,bob",
        description = "users with admin rights"
    )]
    pub admins: Vec<String>,
}
```

### Check that the files are current

`--check` changes nothing and exits 1 when a file differs from what the command would write. A current file prints nothing and exits 0:

```text
exit status 0
```

A stale README prints the command that fixes it. Here the copy in `docs-examples/gendocs/stale/` has `9090` where the struct has `8080`:

```text
configulator: docs-examples/gendocs/stale/README.md is out of date; run configulator --dir docs-examples --type GendocsConfig --markdown --markdown-file docs-examples/gendocs/stale/README.md --env-prefix MYAPP_
exit status 1
```

Run the printed command to update the file.

### Rust pitfalls

**The table shows the prefix you pass.** A check without `--env-prefix` compares a table with no prefix against one with `MYAPP_`, so it reports a file that is current as stale:

```text
configulator: docs-examples/gendocs/README.md is out of date; run configulator --dir docs-examples --type GendocsConfig --markdown --markdown-file docs-examples/gendocs/README.md
exit status 1
```

**A README without the markers is an error,** and the file is not changed. See [Generate docs and a sample config](https://github.com/USA-RedDragon/configulator-rs/blob/16bfa9d0a2185e20563a9b0562b45a9500d67bb4/docs/guides/generate-docs.md).

### Related pages

- [Generate docs and a sample config](https://github.com/USA-RedDragon/configulator-rs/blob/16bfa9d0a2185e20563a9b0562b45a9500d67bb4/docs/guides/generate-docs.md)
- [Check docs in CI and pre-commit](https://github.com/USA-RedDragon/configulator-rs/blob/16bfa9d0a2185e20563a9b0562b45a9500d67bb4/docs/guides/check-docs-in-ci.md)
- [The configulator command](../reference/rust/command-line.md)
<!-- /docgen:include -->
