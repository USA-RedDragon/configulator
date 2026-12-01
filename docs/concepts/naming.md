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
