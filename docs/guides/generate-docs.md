# Generate docs and a sample config

The generator reads the config struct and writes documentation from it: a Markdown table of every option for the README, a commented example config file, and a JSON Schema. Because all of them come from the field declarations, they cannot drift from what the program accepts. This guide covers what is generated, how the table is placed in a README, and how to pass the settings that make the output match the program.

## What is generated

- **The option table.** One row per key, with its description, default, whether it is required, and the environment variable and flag that set it. Secret values never appear.
- **The sample config.** A config file with every key, its default and its description as a comment. JSON and TOML samples have no comments. A secret, and a key with no default, is commented out.
- **The JSON Schema.** A schema for the config file that editors use for completion and checks. Required fields are listed under `required`, and unknown keys are rejected unless the struct allows unknown keys.

The same declarations produce the loading code, so the table, the sample and the schema use the same names, defaults and required fields as the loader.

## Put markers in the README

The generator writes the table between two marker lines and leaves the rest of the file alone. Add the lines where the table should go:

```text
## Configuration

<!-- configulator:begin -->
<!-- configulator:end -->
```

The update replaces everything between the markers and keeps the markers and the rest of the file. A file without both marker lines is not changed, and the generator reports an error. A sample file is replaced whole and is created if it does not exist. Neither write happens when the content is unchanged, so a second run with no change to the struct leaves the files and their modification times as they are.

## Pass the settings the program uses

The table shows names exactly as given to the generator. Pass the same environment prefix, environment separator and flag separator that the program is configured with. A prefix that differs from the one in the program gives a table with variables that the program does not read.

The table has a flag column for every key. For a program that binds no flags, that column names flags the program does not take, so generate the table only for programs that bind flags, or accept the column.

A sample format name that the generator does not support is rejected before anything is written.

## Go

### 1. Declare the config

The struct carries the descriptions, defaults and flags that the generated documents show:

<!-- docgen:code file=v2/examples/guides/gendocs/main.go symbol=Config -->
```go
type Config struct {
	LogLevel string        `name:"log-level" default:"info" description:"log level: debug, info, warn or error"`
	Timeout  time.Duration `name:"timeout" default:"30s" description:"request timeout"`
	HTTP     HTTP          `name:"http"`
	DB       DB            `name:"db"`
	Admins   []string      `name:"admins" default:"alice,bob" description:"users with admin rights"`
}
```
<!-- /docgen:code -->

<!-- docgen:code file=v2/examples/guides/gendocs/main.go symbol=DB -->
```go
type DB struct {
	URL string `name:"url" required:"true" secret:"true" description:"database URL"`
}
```
<!-- /docgen:code -->

`db.url` is required and secret, so the documents mark it as required and leave its value out.

### 2. Add the go:generate lines

Each line runs the generator once, and `go generate` runs them in order. The first writes the loading code. The second writes the table into `README.md`, and the third writes `config.example.yaml`:

<!-- docgen:code file=v2/examples/guides/gendocs/main.go region=generate -->
```go
//go:generate go tool configulator -type Config -flags std
//go:generate go tool configulator -type Config -markdown -markdown-file README.md -env-prefix MYAPP_
//go:generate go tool configulator -type Config -sample -sample-file config.example.yaml
```
<!-- /docgen:code -->

`go tool configulator` runs the version pinned in your `go.mod`, as set up in [Install](../start/01-install.md). Pass `-env-prefix` with the prefix the program uses. If the program sets an `EnvironmentVariableOptions.Separator` or a flag separator other than the defaults, pass `-env-separator` and `-flag-separator` too.

### 3. Run it

Run `go generate` in the package directory. The README now has the table:

<!-- docgen:code file=v2/examples/guides/gendocs/README.md -->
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
<!-- /docgen:code -->

And `config.example.yaml` has the commented sample:

<!-- docgen:code file=v2/examples/guides/gendocs/config.example.yaml -->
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
<!-- /docgen:code -->

Without `-markdown-file`, `-markdown` prints the table to standard output, headed by a `Configuration` title, which is useful for a quick look:

<!-- docgen:output exec="cd v2/examples/guides/gendocs && go tool configulator -type Config -markdown -env-prefix MYAPP_" -->
```text
# Configuration

| Key         | Type           | Default     | Environment       | Flag          | Description                           |
|-------------|----------------|-------------|-------------------|---------------|---------------------------------------|
| `log-level` | string         | `info`      | `MYAPP_LOG_LEVEL` | `--log-level` | log level: debug, info, warn or error |
| `timeout`   | string         | `30s`       | `MYAPP_TIMEOUT`   | `--timeout`   | request timeout                       |
| `http.host` | string         | `localhost` | `MYAPP_HTTP_HOST` | `--http.host` | listen address                        |
| `http.port` | integer        | `8080`      | `MYAPP_HTTP_PORT` | `--http.port` | listen port                           |
| `db.url`    | string         |             | `MYAPP_DB_URL`    | `--db.url`    | database URL (required) (secret)      |
| `admins`    | list of string | `alice,bob` | `MYAPP_ADMINS`    | `--admins`    | users with admin rights               |
```
<!-- /docgen:output -->

### Other formats

`-format` picks the sample syntax for `-sample`: `yaml` (the default, with comments), `json` or `toml`.

<!-- docgen:output exec="cd v2/examples/guides/gendocs && go tool configulator -type Config -sample -format json" -->
```text
{
  "log-level": "info",
  "timeout": "30s",
  "http": {
    "host": "localhost",
    "port": 8080
  },
  "db": {},
  "admins": [
    "alice",
    "bob"
  ]
}
```
<!-- /docgen:output -->

<!-- docgen:output exec="cd v2/examples/guides/gendocs && go tool configulator -type Config -sample -format toml" -->
```text
log-level = "info"
timeout = "30s"
admins = ["alice", "bob"]

[http]
host = "localhost"
port = 8080

[db]
```
<!-- /docgen:output -->

`-schema` prints the JSON Schema:

<!-- docgen:output exec="cd v2/examples/guides/gendocs && go tool configulator -type Config -schema" -->
```text
{
  "$schema": "http://json-schema.org/draft-07/schema#",
  "additionalProperties": false,
  "properties": {
    "admins": {
      "default": [
        "alice",
        "bob"
      ],
      "description": "users with admin rights",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "db": {
      "additionalProperties": false,
      "properties": {
        "url": {
          "description": "database URL",
          "type": "string"
        }
      },
      "required": [
        "url"
      ],
      "type": "object"
    },
    "http": {
      "additionalProperties": false,
      "properties": {
        "host": {
          "default": "localhost",
          "description": "listen address",
          "type": "string"
        },
        "port": {
          "default": 8080,
          "description": "listen port",
          "type": "integer"
        }
      },
      "type": "object"
    },
    "log-level": {
      "default": "info",
      "description": "log level: debug, info, warn or error",
      "type": "string"
    },
    "timeout": {
      "default": "30s",
      "description": "request timeout",
      "type": "string"
    }
  },
  "title": "Configuration",
  "type": "object"
}
```
<!-- /docgen:output -->

`-sample-file` works with `-format` as well, so `-sample -format json -sample-file config.example.json` writes the JSON sample to a file.

### Go pitfalls

**Missing markers are an error.** A file without the begin and end lines is not changed:

<!-- docgen:output exec="cd v2/examples/guides/gendocs && mkdir stale && printf '# myapp\n' > stale/README.md && go tool configulator -type Config -markdown -markdown-file stale/README.md 2>&1; echo \"exit status $?\"; rm -rf stale" -->
```text
configulator: stale/README.md: needs a <!-- configulator:begin --> line followed by a <!-- configulator:end --> line
exit status 1
```
<!-- /docgen:output -->

**The table shows the names you pass.** `-env-prefix` is used verbatim. With `-flags none` the table still lists `--key` for every key, and the environment column drops the prefix unless `-env-prefix` is set.

**A wrong format name is rejected before anything is written:**

<!-- docgen:output exec="cd v2/examples/guides/gendocs && go tool configulator -type Config -sample -format xml 2>&1; echo \"exit status $?\"" -->
```text
configulator: -format must be yaml, json or toml (got "xml")
exit status 2
```
<!-- /docgen:output -->

The generator loads the package with the Go type checker, so a package that does not compile fails with a type error.

### Related pages

- [Check docs in CI and pre-commit](check-docs-in-ci.md)
- [The generator](../concepts/generator.md)
- [The option table](../reference/go/markdown-table.md)
- [Command-line options](../reference/go/command-line.md)
- [Struct tags](../reference/go/struct-tags.md)

<!-- docgen:include repo=rust file=docs/guides/generate-docs.md section=Rust level=2 -->
## Rust

### What the derive gives you and what the command gives you

`#[derive(Config)]` writes the loader. It also adds three methods that work at run time, with no extra tool. They render the same documents as the command, from the same field list:

- `Configulator::<C>::json_schema()` returns the JSON Schema.
- `Configulator::<C>::sample_config()` returns the commented YAML sample.
- `config.print_config()` returns one `path = value` line per field, with secrets as `(redacted)`.

```rust
fn main() {
    let sample = Configulator::<GendocsConfig>::sample_config();
    println!("sample_config():");
    println!("{}", sample.lines().take(3).collect::<Vec<_>>().join("\n"));
    let schema = Configulator::<GendocsConfig>::json_schema();
    println!("json_schema():");
    println!("{}", schema.lines().take(3).collect::<Vec<_>>().join("\n"));
    let defaults = Configulator::<GendocsConfig>::defaults_only().expect("defaults parse");
    println!("print_config():");
    print!("{}", defaults.print_config());
}
```

```text
sample_config():
# Sample configuration
# log level: debug, info, warn or error
log-level: "info"
json_schema():
{
  "$schema": "http://json-schema.org/draft-07/schema#",
  "additionalProperties": false,
print_config():
log-level = info
timeout = 30s
http.host = localhost
http.port = 8080
db.url = (redacted)
admins = [alice bob]
```

`configulator-cli` reads the `.rs` files of your crate and prints the same schema and sample, plus the Markdown table, as text or into a file. It does not build or run your program, so it works in a pre-commit hook or a CI step before anything compiles. Use the methods when the program serves or prints its own schema. Use the command to keep files in the repository current.

The command rebuilds the field list from source. The crate's golden tests keep its schema and sample output in step with the derive's. A struct it cannot read, such as one that the derive would reject, is an error and nothing is printed.

### Declare the config

The guide documents this struct. `db.url` is required and secret, so the documents mark it as required and leave its value out:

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

```rust
#[derive(Config, Debug)]
pub struct GendocsDb {
    #[configulator(name = "url", required, secret, description = "database URL")]
    pub url: String,
}
```

### Run the command by hand

`--type` is the name of the root struct alone. `--dir` is the crate directory to scan, `.` by default, and `target/` is skipped. Without a file flag, the output goes to standard output. The table, with the prefix that the program uses:

```text
# Configuration

| Key         | Type           | Default     | Environment       | Flag          | Description                           |
|-------------|----------------|-------------|-------------------|---------------|---------------------------------------|
| `log-level` | string         | `info`      | `MYAPP_LOG_LEVEL` | `--log-level` | log level: debug, info, warn or error |
| `timeout`   | string         | `30s`       | `MYAPP_TIMEOUT`   | `--timeout`   | request timeout                       |
| `http.host` | string         | `localhost` | `MYAPP_HTTP_HOST` | `--http.host` | listen address                        |
| `http.port` | integer        | `8080`      | `MYAPP_HTTP_PORT` | `--http.port` | listen port                           |
| `db.url`    | string         |             | `MYAPP_DB_URL`    | `--db.url`    | database URL (required) (secret)      |
| `admins`    | list of string | `alice,bob` | `MYAPP_ADMINS`    | `--admins`    | users with admin rights               |
```

Add `--markdown-file README.md` to write the table between the markers, and `--sample-file config.example.yaml` to write the sample. The first run on a README that has the markers:

```markdown
<!-- configulator:begin -->
<!-- configulator:end -->
```

The command replaces what is between them and keeps the markers and the rest of the file. A file with no `configulator:begin` line, or with two, is an error and is not changed. A sample file is created when it does not exist. Neither write happens when the content is unchanged.

### Sample formats and the schema

`--format` picks the sample syntax: `yaml` (the default, with comments), `json` or `toml`. JSON and TOML have no comments, and a secret has no key at all.

```text
{
  "log-level": "info",
  "timeout": "30s",
  "http": {
    "host": "localhost",
    "port": 8080
  },
  "db": {},
  "admins": [
    "alice",
    "bob"
  ]
}
```

```text
log-level = "info"
timeout = "30s"
admins = ["alice", "bob"]

[http]
host = "localhost"
port = 8080

[db]
```

`--schema` prints the JSON Schema. An editor can use it to complete and check a config file:

```text
{
  "$schema": "http://json-schema.org/draft-07/schema#",
  "additionalProperties": false,
  "properties": {
    "admins": {
      "default": [
        "alice",
        "bob"
      ],
      "description": "users with admin rights",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "db": {
      "additionalProperties": false,
      "properties": {
        "url": {
          "description": "database URL",
          "type": "string"
        }
      },
      "required": [
        "url"
      ],
      "type": "object"
    },
    "http": {
      "additionalProperties": false,
      "properties": {
        "host": {
          "default": "localhost",
          "description": "listen address",
          "type": "string"
        },
        "port": {
          "default": 8080,
          "description": "listen port",
          "type": "integer"
        }
      },
      "type": "object"
    },
    "log-level": {
      "default": "info",
      "description": "log level: debug, info, warn or error",
      "type": "string"
    },
    "timeout": {
      "default": "30s",
      "description": "request timeout",
      "type": "string"
    }
  },
  "title": "Configuration",
  "type": "object"
}
```

The file written by `--sample-file` takes the same `--format`.

### Run it from a build script, an xtask or pre-commit

A Rust workspace has no `go generate`, so nothing runs the command for you. Pick one place to run it:

- **An xtask or a build script.** Run the `configulator` binary with `std::process::Command`. This xtask updates both files, or checks them when it gets `check`. It runs `configulator` from the `PATH`, or the program in `CONFIGULATOR`:

```rust
use std::process::{Command, ExitCode};

const TARGETS: [(&str, &[&str]); 2] = [
    (
        "README.md",
        &[
            "--markdown",
            "--markdown-file",
            "README.md",
            "--env-prefix",
            "MYAPP_",
        ],
    ),
    (
        "config.example.yaml",
        &["--sample", "--sample-file", "config.example.yaml"],
    ),
];

fn main() -> ExitCode {
    let check = std::env::args().nth(1).as_deref() == Some("check");
    let program = std::env::var("CONFIGULATOR").unwrap_or_else(|_| "configulator".into());
    let mut status = ExitCode::SUCCESS;
    for (file, args) in TARGETS {
        let mut command = Command::new(&program);
        command.args(["--type", "GendocsConfig"]).args(args);
        if check {
            command.arg("--check");
        }
        match command.status() {
            Ok(s) if s.success() => {}
            Ok(_) => status = ExitCode::FAILURE,
            Err(e) => {
                eprintln!("xtask: cannot run {program} for {file}: {e}");
                return ExitCode::FAILURE;
            }
        }
    }
    status
}
```

  A build script runs with the package directory as its working directory, and it can make the same calls. Prefer an xtask, so that an ordinary build does not rewrite tracked files.
- **pre-commit.** The repository ships hooks that install the matching version for you. See [Check docs in CI and pre-commit](https://github.com/USA-RedDragon/configulator-rs/blob/16bfa9d0a2185e20563a9b0562b45a9500d67bb4/docs/guides/check-docs-in-ci.md).
- **By hand,** after each change to the struct.

### Rust pitfalls

**A bad declaration stops the command.** It rejects the declarations that the derive rejects, so it never documents a struct that does not compile. The message names the type and the field, and the exit status is 1:

```rust
use configulator::Config;

#[derive(Config)]
struct EmptyDefault {
    #[configulator(name = "user", default = "")]
    user: String,
}

fn main() {}
```

```text
configulator: EmptyDefault.user: empty default; remove it, the field's zero value is used without a default
exit status 1
```

**A type the command cannot find is an error:**

```text
configulator: type Nope not found in the scanned tree
exit status 1
```

**A wrong format is rejected before anything is written:**

```text
configulator: --format must be yaml, json or toml (got "xml")
exit status 2
```

**The table shows the names you pass.** Use the same `--env-prefix`, `--env-separator` and `--flag-separator` as the program. The defaults are no prefix, `_` and `.`.

### Related pages

- [Check docs in CI and pre-commit](https://github.com/USA-RedDragon/configulator-rs/blob/16bfa9d0a2185e20563a9b0562b45a9500d67bb4/docs/guides/check-docs-in-ci.md)
- [The generator](https://github.com/USA-RedDragon/configulator-rs/blob/16bfa9d0a2185e20563a9b0562b45a9500d67bb4/docs/concepts/generator.md)
- [The configulator command](../reference/rust/command-line.md)
- [Derive attributes](../reference/rust/attributes.md)
<!-- /docgen:include -->
