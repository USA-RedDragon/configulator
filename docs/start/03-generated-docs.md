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
