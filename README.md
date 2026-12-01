# Configulator

[![go.mod version](https://img.shields.io/github/go-mod/go-version/USA-RedDragon/configulator.svg?filename=v2/go.mod)](https://github.com/USA-RedDragon/configulator) [![coverage](https://raw.githubusercontent.com/USA-RedDragon/configulator/main/.github/badges/coverage-v2.svg)](https://github.com/USA-RedDragon/configulator/actions/workflows/v2.yaml) [![License](https://badgen.net/github/license/USA-RedDragon/configulator)](https://github.com/USA-RedDragon/configulator/blob/main/LICENSE)

Load one config struct from defaults, a config file, environment variables
and command-line flags, in that order of priority. The same struct gives you a
table of the options for your README and a sample config file, so the docs
match the code.

There are two libraries with the same behavior, checked against one shared
[spec](spec/SPEC.md):

- configulator, for Go, in this repository. `go generate` writes the loading
  code, so there is no reflection at run time.
- [configulator-rs](https://github.com/USA-RedDragon/configulator-rs), for
  Rust. A derive macro writes the loading code, and clap parses the flags.

Docs for both: https://usa-reddragon.github.io/configulator/

## Pick a guide

| You have | Use | Guide |
| -------- | --- | ----- |
| A Go app with cobra | `flags/pflag`, the default of `-flags` | [Use command-line flags](docs/guides/command-line-flags.md) |
| A Go app with cobra subcommands | `flags/pflag`, bound to `PersistentFlags()` | [Use subcommands](docs/guides/subcommands.md) |
| A Go app with the standard `flag` package | `flags/std`, with `-flags std` | [Use command-line flags](docs/guides/command-line-flags.md) |
| A Go app with no flags | A file and environment variables, with `-flags none` | [Load a config file](docs/guides/load-a-config-file.md) |
| A Rust app with clap | The `configulator-rs` crate and its derive | [configulator-rs](https://github.com/USA-RedDragon/configulator-rs) |
| Another config library or hand-rolled loading | The same names and files, loaded by generated code | [Migrate from another config loader](docs/guides/migrate.md) |

The step by step tutorial starts at [Install](docs/start/01-install.md).

## Installation

Requires Go 1.27 or later.

```sh
go get github.com/USA-RedDragon/configulator/v2
go get -tool github.com/USA-RedDragon/configulator/v2/cmd/configulator
```

## Getting started

```go
package main

//go:generate go tool configulator -type Config

import (
	"fmt"
	"log"

	"github.com/goccy/go-yaml"
	"github.com/spf13/pflag"

	configulator "github.com/USA-RedDragon/configulator/v2"
	cpflag "github.com/USA-RedDragon/configulator/v2/flags/pflag"
)

type Config struct {
	LogLevel string `name:"log-level" default:"info" description:"log level"`
	HTTP     HTTP   `name:"http"`
}

type HTTP struct {
	Host string `name:"host" default:"localhost" description:"listen address"`
	Port uint16 `name:"port" default:"8080" description:"listen port"`
}

func (c Config) Validate() error { return nil }

func main() {
	c := configulator.New(ConfigSchema()).
		WithEnvironmentVariables(&configulator.EnvironmentVariableOptions{Prefix: "MYAPP_", Separator: "_"}).
		WithFile(&configulator.FileOptions{
			Search:   []string{"config.yaml"},
			Decoders: configulator.Decoders{".yaml": yaml.Unmarshal},
		})
	cpflag.Bind(c, pflag.CommandLine, ConfigPFlagHooks(), nil)
	pflag.Parse()

	cfg, err := c.Load()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(cfg.HTTP.Host, cfg.HTTP.Port)
}
```

Run `go generate ./...` to write `config_configulator.go`. Now `http.port`
can be set with `http: {port: 9000}` in `config.yaml`, `MYAPP_HTTP_PORT=9000`,
or `--http.port=9000`, and `--config` picks a different file.

More in [v2/examples](v2/examples): [all](v2/examples/all) (YAML, cobra,
origin report), [minimal](v2/examples/minimal), [jsonv2](v2/examples/jsonv2)
(no flags), [toml](v2/examples/toml) and [stdflag](v2/examples/stdflag).

## Features

- Configuration from, lowest to highest priority:
  - Defaults in struct tags
  - Files: JSON is built in (`encoding/json/v2`); YAML, TOML or anything
    else works by registering a decoder for its file extension
  - Environment variables
  - Command-line flags, using `spf13/pflag` or the standard library `flag`
    (or no flag library at all, with `-flags=none`)
- No reflection at runtime: `go generate` writes the loading code
- Supported types:
  - Every scalar, including complex numbers (`1+2i`)
  - Nested structs
  - Pointers to any of the scalar or struct types here, for optional values
  - Slices of scalars
  - Maps and slices of structs (files only)
  - These standard library types:
    - `time.Duration` (`30s`)
    - `time.Month` (`March` or `3`)
    - `*time.Location` (`America/New_York`)
    - `net.IPNet` (`10.0.0.0/8`)
    - `net.TCPAddr` and `net.UDPAddr` (`host:port`)
    - `net.HardwareAddr` (`aa:bb:cc:dd:ee:ff`)
    - `url.URL`
    - `os.FileMode` (`0644`)
  - Any other struct, slice or map type with an `UnmarshalText` method,
    such as `netip.Addr` or `net.IP`
- Shell completion works with cobra: it completes the config flags, and
  `--config` completes files with the extensions you registered decoders for
- Bool flags take a value only after `=`, as in pflag: `--debug` sets true,
  `--debug=false` sets false, and in `--debug false` the `false` is the next
  argument
- Subcommands work with cobra: bind the root command's `PersistentFlags()`
  and the config flags are accepted before or after any subcommand, while
  the subcommand keeps its own flags and arguments
- `Report()` lists where each field's value came from: its default, the
  config file, an environment variable or a flag, naming which one
- Fields tagged `secret:"true"` are redacted in `PrintConfig()` output and in
  error messages, and their defaults are left out of the generated docs,
  samples and flag help
- Fields tagged `required:"true"` make `Load()` fail if nothing sets them. A
  required struct is set when any field in it is. Inside an optional struct
  or a list or map element, it's only checked when that struct or element
  exists
- The generator can also print a JSON Schema, a sample config file (YAML,
  JSON or TOML), or a Markdown table of every option

## Struct tags

| Tag | Meaning |
| --- | --- |
| `name:"key"` | Key in files, env and flags. Falls back to the `json` or `yaml` tag |
| `default:"value"` | Default value, checked when generating. A list default is split with `WithArraySeparator` (default `,`) and parsed at load. A default on a type with its own `UnmarshalText` (like `netip.Addr`) is also parsed at load, since the generator can't run that method; a bad one makes `Load()` return a `ParseError` from `default tag`. An empty `default:""` is an error |
| `description:"text"` | Flag help text, and the description in generated docs |
| `env:"NAME"` | Use `NAME` for this field's part of the env var name. `env:"-"` skips env |
| `flag:"name"` | Use `name` for this field's part of the flag name. `flag:"-"` skips flags |
| `short:"p"` | Flag shorthand (pflag only). `-h`, `-c` (the config file flag) and duplicates are rejected when generating |
| `secret:"true"` | Redact in `PrintConfig()`, error messages, generated docs and flag help |
| `required:"true"` | `Load()` fails if nothing sets it |
| `opaque:"true"` | Decode a named scalar type with its `UnmarshalText` method instead of as a number or string |

Env var names are the prefix plus each level's name, uppercased, with `-`
turned into `_`, joined by the separator: `http.listen-port` is
`MYAPP_HTTP_LISTEN_PORT`. The separator defaults to `_`. Before v2.4.0 it
defaulted to `__`, so set `Separator: "__"` to keep those names.

## Generator flags

| Flag | Meaning |
| --- | --- |
| `-type` | Config type (required) |
| `-dir` | Package directory, default `.` |
| `-output` | Output file, default `<type>_configulator.go` (lowercased) |
| `-flags` | `pflag` (default), `std` or `none` |
| `-no-validate` | Don't require a `Validate() error` method |
| `-config-flag` | The config file flag name, default `config`. If you set `FileOptions.FlagName`, pass the same name here so a field can't take it. Empty means no config file flag |
| `-config-shorthand` | The config file flag shorthand, default `c`. If you set `FileOptions.Shorthand`, pass the same letter here so a `short:` tag can't take it. Empty means no shorthand |
| `-schema` | Print a JSON Schema instead of generating code. It rejects unknown keys like `StrictJSON` does; for YAML or TOML, use the decoder's strict mode to match |
| `-sample` | Print a sample config instead of generating code. `-format` picks `yaml` (default), `json` or `toml` |
| `-markdown` | Print a Markdown table of every option instead of generating code. `-env-prefix`, `-env-separator` and `-flag-separator` set how names are shown |
| `-markdown-file` | With `-markdown`, write the table into a file between the configulator markers |
| `-sample-file` | With `-sample`, write the sample to a file, such as `config.example.yaml` |
| `-check` | With `-markdown-file` or `-sample-file`, exit 1 if the file is out of date instead of writing it |

## Config docs and example config

`-sample -sample-file config.example.yaml` writes a commented example config.
For the README, put the markers where the table should go:

```markdown
## Configuration

<!-- configulator:begin -->
<!-- configulator:end -->
```

Then fill it in from `go generate`, pre-commit, or CI:

```go
//go:generate go tool configulator -type Config -markdown -markdown-file ../../README.md -env-prefix MYAPP_
//go:generate go tool configulator -type Config -sample -sample-file ../../config.example.yaml
```

```yaml
# .pre-commit-config.yaml
repos:
  - repo: https://github.com/USA-RedDragon/configulator
    rev: v2.6.0
    hooks:
      - id: configulator-generate
        args: [-dir, internal/config, -type, Config]
      - id: configulator-markdown
        args: [-dir, internal/config, -type, Config, -markdown-file, README.md, -env-prefix, MYAPP_]
      - id: configulator-sample
        args: [-dir, internal/config, -type, Config, -sample-file, config.example.yaml]
```

In GitHub Actions, the
[configulator-docs reusable workflow](https://github.com/USA-RedDragon/reusable-actions#configulator-docs-workflow)
fails pull requests from forks when the README or example config is stale.
It commits the update on pushes to the default branch and on pull requests
from branches in the same repository, such as Renovate's. It generates in a
read-only job and commits from a separate job, using a GitHub App token,
that runs no repository code:

```yaml
jobs:
  config-docs:
    permissions:
      contents: read
    uses: USA-RedDragon/reusable-actions/.github/workflows/configulator-docs.yaml@v2
    with:
      dir: internal/config
      type: Config
      env-prefix: MYAPP_
      app-id: ${{ vars.AUTO_COMMIT_APP_ID }}
    secrets:
      app-key: ${{ secrets.AUTO_COMMIT_APP_KEY }}
```

The hooks and the workflow run `go tool configulator`, so they use the version
in your `go.mod`.

## v1

v1 is the root module, `github.com/USA-RedDragon/configulator`. It uses
reflection, gets bug fixes only, and new code should use v2.

<details>
<summary>v1 documentation</summary>

### Features

- Supports configuration from:
  - YAML or JSON files
  - Environment variables
  - Command line arguments (`spf13/pflag`)

### Supported types

Working: all scalars except complex, structs, arrays of scalars.

Not working: maps, arrays of maps, arrays of structs, multi-dimensional
arrays, complex scalars.

### Usage

v1 uses the `name`, `default`, and `description` tags. Fields without a
`name` tag are ignored. The name can also come from a `json` or `yaml` tag.

```go
// Field appears in config files, environment variables, and command line arguments as key "myName".
Field int `name:"myName"`

// Field has a description if seen in the CLI's --help
Field int `name:"myName" description:"this text appears in the help section of the CLI"`

// Field has a default value of 1
Field int `name:"myName" default:"1"`
```

Keys are matched case-insensitively across layers (`http.host` in YAML is
`HTTP__HOST` in the environment), so v1 can't tell apart two fields whose
names differ only in case. Nested env var names use the Go field name, not
the tag name.

</details>
