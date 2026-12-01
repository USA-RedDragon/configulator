# Mark secrets

Mark a field as a secret so its value stays out of the printed config, out of error messages, and out of the generated documentation and flag help. The program still reads the real value from the field.

## What a secret hides

- **The printed config.** The call a program makes to log its settings at start-up prints one `path = value` line per leaf. A secret prints as `(redacted)`, whatever layer set it. A whole list or map of structs that holds a secret anywhere prints as `(redacted)` too.
- **Error messages.** No error quotes the value of a secret field, whatever layer it came from. A value that fails to parse is reported as `(redacted)`, and the message names the field and the source, such as the variable, but not the parser's reason, because a parser's message can quote its input.
- **Flag help.** Help shows the default of each flag except for secret fields.
- **Generated documentation.** The Markdown table marks the field as secret and leaves the default column empty. The sample config comments out each secret and writes `(secret)` in place of the value.

The secret is still loaded from every layer, and the field holds the real value. Only the display changes.

## Why it works this way

- A config is printed in start-up logs, in bug reports and in errors. Redaction in the library means a program does not have to remember which fields to skip each time it prints.
- A default on a secret is a development value. The docs and the help omit it so a table or a help run cannot publish a credential that someone later uses in production.
- An environment variable is the usual home for a secret, because it is not written into a file in the repository. See [Read environment variables](environment-variables.md).

## Pitfalls

**Only the display is hidden.** Marking a field does not encrypt the value or stop the program from printing it. Code that formats the field itself prints it. A value passed as a flag shows in the process list of the machine, so pass secrets by environment variable or file.

**Secrets in a file.** A value in a config file is plain text on disk. Keep such a file out of version control and set its permissions to the owner alone.

**An error about a secret value does not show the value.** That keeps the log safe, and it also means the message cannot say that a given text is not a number. Read the parser's reason in the message and check the source.

## Go

### Tag the fields

Add `secret:"true"` to the field. The config has a database password, an API key with a development default, and a numeric PIN:

<!-- docgen:code file=v2/examples/guides/secrets/main.go symbol=Config -->
```go
type Config struct {
	LogLevel string `name:"log-level" default:"info" description:"log level"`
	DB       DB     `name:"db"`
	API      API    `name:"api"`
}
```
<!-- /docgen:code -->

<!-- docgen:code file=v2/examples/guides/secrets/main.go symbol=DB -->
```go
type DB struct {
	Host     string `name:"host" default:"db.example.com" description:"database host"`
	Password string `name:"password" secret:"true" description:"database password"`
}
```
<!-- /docgen:code -->

<!-- docgen:code file=v2/examples/guides/secrets/main.go symbol=API -->
```go
type API struct {
	Key string `name:"key" secret:"true" default:"dev-only-key" description:"API key"`
	PIN uint16 `name:"pin" secret:"true" description:"four digit PIN"`
}
```
<!-- /docgen:code -->

### Print the config

`PrintConfig` is the call a program makes to log its settings at start-up. The program loads the config, prints it, and then uses the key in code, which it shows by printing its length:

<!-- docgen:code file=v2/examples/guides/secrets/main.go region=run -->
```go
func run(args []string, getenv configulator.Getenv, out io.Writer) error {
	fs := pflag.NewFlagSet("secrets", pflag.ContinueOnError)
	fs.SetOutput(out)
	c := configulator.New(ConfigSchema()).
		WithEnviron(getenv).
		WithEnvironmentVariables(&configulator.EnvironmentVariableOptions{Prefix: "MYAPP_"})
	cpflag.Bind(c, fs, ConfigPFlagHooks(), nil)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, pflag.ErrHelp) {
			return nil
		}
		return err
	}
	cfg, err := c.Load()
	if err != nil {
		return err
	}
	fmt.Fprint(out, cfg.PrintConfig())
	fmt.Fprintf(out, "key length: %d\n", len(cfg.API.Key))
	return nil
}
```
<!-- /docgen:code -->

<!-- docgen:output exec="cd v2/examples/guides/secrets && MYAPP_DB_PASSWORD=hunter2 MYAPP_API_PIN=1234 go run ." -->
```text
log-level = info
db.host = db.example.com
db.password = (redacted)
api.key = (redacted)
api.pin = (redacted)
key length: 12
```
<!-- /docgen:output -->

Every secret prints as `(redacted)`. The default of `api.key` is in use, and `key length` shows that the field holds the real value.

### Flag help leaves out the default

`--api.key` has a default, and the help does not print it. The non-secret fields print theirs:

<!-- docgen:output exec="cd v2/examples/guides/secrets && go run . --help" -->
```text
Usage of secrets:
      --api.key string       API key
      --api.pin string       four digit PIN
      --db.host string       database host (default "db.example.com")
      --db.password string   database password
      --log-level string     log level (default "info")
```
<!-- /docgen:output -->

### Generated documentation

The generated Markdown table marks the field as secret and leaves the default column empty, although `api.key` has one:

<!-- docgen:output exec="cd v2/examples/guides/secrets && go tool configulator -type Config -markdown -env-prefix MYAPP_" -->
```text
# Configuration

| Key           | Type    | Default          | Environment         | Flag            | Description                |
|---------------|---------|------------------|---------------------|-----------------|----------------------------|
| `log-level`   | string  | `info`           | `MYAPP_LOG_LEVEL`   | `--log-level`   | log level                  |
| `db.host`     | string  | `db.example.com` | `MYAPP_DB_HOST`     | `--db.host`     | database host              |
| `db.password` | string  |                  | `MYAPP_DB_PASSWORD` | `--db.password` | database password (secret) |
| `api.key`     | string  |                  | `MYAPP_API_KEY`     | `--api.key`     | API key (secret)           |
| `api.pin`     | integer |                  | `MYAPP_API_PIN`     | `--api.pin`     | four digit PIN (secret)    |
```
<!-- /docgen:output -->

The sample config comments out each secret and writes `(secret)` in place of the value:

<!-- docgen:output exec="cd v2/examples/guides/secrets && go tool configulator -type Config -sample" -->
```text
# Sample configuration
# log level
log-level: "info"
db:
  # database host
  host: "db.example.com"
  # database password
  # password: "(secret)"
api:
  # API key
  # key: "(secret)"
  # four digit PIN
  # pin: "(secret)"
```
<!-- /docgen:output -->

### Go pitfalls

**An error about a secret value.** `MYAPP_API_PIN=12x4` fails to parse. The message names the field and the variable, and the value is `(redacted)`:

<!-- docgen:output exec="cd v2/examples/guides/secrets && env MYAPP_API_PIN=12x4 go run ." exit=1 -->
```text
error: api.pin: cannot parse "(redacted)" from MYAPP_API_PIN: strconv.ParseUint: parsing "(redacted)": invalid syntax
exit status 1
```
<!-- /docgen:output -->

**Formatting the field yourself.** Code that formats `cfg.DB.Password` prints the real value, because `secret:"true"` changes only what the library displays.

### Go reference

- [Struct tags](../reference/go/struct-tags.md) for `secret`, `default` and `description`.
- [Errors](../reference/go/errors.md) for how errors name a field and a source.
- [Layers and precedence](../concepts/layers.md) for the layers that can set a secret.
- [Package configulator](../reference/go/configulator.md) for `PrintConfig`.
- [Require a setting](required-settings.md) for a secret that must be present.

<!-- docgen:include repo=rust file=docs/guides/secrets.md section=Rust level=2 -->
## Rust

### Mark the fields

Add `secret` to the field attribute. The config has a database password, an API key with a development default, a numeric PIN, and a list of nodes that each hold a token:

```rust
#[derive(Config, Debug)]
pub struct SecretsApp {
    #[configulator(name = "log-level", default = "info", description = "log level")]
    pub log_level: String,

    #[configulator(name = "db", nested)]
    pub db: SecretsDb,

    #[configulator(name = "api", nested)]
    pub api: SecretsApi,

    #[configulator(name = "nodes", nested)]
    pub nodes: Vec<SecretsNode>,
}
```

```rust
#[derive(Config, Debug)]
pub struct SecretsDb {
    #[configulator(
        name = "host",
        default = "db.example.com",
        description = "database host"
    )]
    pub host: String,

    #[configulator(name = "password", secret, description = "database password")]
    pub password: String,
}
```

```rust
#[derive(Config, Debug)]
pub struct SecretsApi {
    #[configulator(
        name = "key",
        secret,
        default = "dev-only-key",
        description = "API key"
    )]
    pub key: String,

    #[configulator(name = "pin", secret, description = "four digit PIN")]
    pub pin: u16,
}
```

```rust
#[derive(Config, Debug)]
pub struct SecretsNode {
    #[configulator(name = "name", description = "node name")]
    pub name: String,

    #[configulator(name = "token", secret, description = "node token")]
    pub token: String,
}
```

The nodes come from a config file. The password and the PIN come from the environment:

```yaml
nodes:
  - name: east
    token: tok_east_1
  - name: west
    token: tok_west_2
```

### Print the config

`print_config()` returns one `path = value` line per leaf. The program loads the config, prints it, and then uses the key in code, which it shows by printing its length:

```rust
let loaded = Configulator::<SecretsApp>::new()
    .with_cli_command(clap::Command::new("myapp"))
    .with_file(FileOptions {
        explicit: Some("docs-examples/data/secrets-nodes.yaml".into()),
        ..FileOptions::new(serde_loader(|s| serde_yaml_ng::from_str(s)))
    })
    .with_environment_variables(EnvironmentVariableOptions {
        prefix: "MYAPP_".into(),
        separator: "_".into(),
    })
    .with_cli_flags(CLIFlagOptions {
        separator: ".".into(),
    })
    .with_env_vars(env)
    .with_cli_args(args)
    .load_without_validation();
match loaded {
    Ok(cfg) => {
        print!("{}", cfg.print_config());
        println!("key length: {}", cfg.api.key.len());
    }
    Err(ConfigulatorError::CLIError(e)) => print!("{e}"),
    Err(e) => println!("{e}"),
}
```

```text
log-level = info
db.host = db.example.com
db.password = (redacted)
api.key = (redacted)
api.pin = (redacted)
nodes = (redacted)
key length: 12
```

Every secret prints as `(redacted)`, whatever layer set it. A `Vec` or a map of structs prints as one `(redacted)` line when any field in its elements is a secret, so `nodes` shows no names. The default of `api.key` is in use, and `key length` shows that the field holds the real value.

### Flag help leaves out the default

`--api.key` has a default, and the help does not print it. The non-secret flags print theirs:

```text
Usage: myapp [OPTIONS]

Options:
  -c, --config <config>            config file
      --log-level <log-level>      log level [default: info]
      --db.host <db.host>          database host [default: db.example.com]
      --db.password <db.password>  database password
      --api.key <api.key>          API key
      --api.pin <api.pin>          four digit PIN
  -h, --help                       Print help
```

### Generated documentation

`configulator --markdown` marks the field as secret and leaves the default column empty, although `api.key` has one. A collection of structs has no env var or flag, so its env and flag cells hold a dash:

| Key             | Type            | Default          | Environment         | Flag            | Description                |
|-----------------|-----------------|------------------|---------------------|-----------------|----------------------------|
| `log-level`     | string          | `info`           | `MYAPP_LOG_LEVEL`   | `--log-level`   | log level                  |
| `db.host`       | string          | `db.example.com` | `MYAPP_DB_HOST`     | `--db.host`     | database host              |
| `db.password`   | string          |                  | `MYAPP_DB_PASSWORD` | `--db.password` | database password (secret) |
| `api.key`       | string          |                  | `MYAPP_API_KEY`     | `--api.key`     | API key (secret)           |
| `api.pin`       | integer         |                  | `MYAPP_API_PIN`     | `--api.pin`     | four digit PIN (secret)    |
| `nodes`         | list of objects |                  | —                   | —               |                            |
| `nodes[].name`  | string          |                  | —                   | —               | node name                  |
| `nodes[].token` | string          |                  | —                   | —               | node token (secret)        |

`configulator --sample` comments out each secret and writes `(secret)` in place of the value:

```text
# Sample configuration
# log level
log-level: "info"
db:
  # database host
  host: "db.example.com"
  # database password
  # password: "(secret)"
api:
  # API key
  # key: "(secret)"
  # four digit PIN
  # pin: "(secret)"
# nodes:
#   - name: ""
#     token: "(secret)"
```

The JSON and TOML samples leave secret fields out instead of commenting them. `api` is an empty object because both of its fields are secrets:

```text
{
  "log-level": "info",
  "db": {
    "host": "db.example.com"
  },
  "api": {},
  "nodes": []
}
```

```text
log-level = "info"
nodes = []

[db]
host = "db.example.com"

[api]
```

### Rust pitfalls

**An error about a secret value.** `MYAPP_API_PIN=12x4` fails to parse. The message names the field and the variable, and the value is `(redacted)`:

```text
api.pin: cannot parse "(redacted)" from MYAPP_API_PIN: invalid value
```

A flag gives the same error with the flag as the source:

```text
api.pin: cannot parse "(redacted)" from --api.pin: invalid value
```

In Rust the parser's own reason is also hidden. A secret always reports `invalid value`, so the message cannot say that the text was not a number. Check the source named in the message.

**Formatting the field yourself.** Code that formats `cfg.db.password`, or prints the whole struct with `{:?}`, shows the real value. `secret` changes only what the library displays. A `Debug` derive on the config struct prints every field, secrets included, so log `print_config()` and not `{:?}`.

### Related

- [Attributes](../reference/rust/attributes.md) for `secret`, `default` and `description`.
- [Errors](../reference/rust/errors.md) for `ParseError` and its `value` field.
- [Command line](../reference/rust/command-line.md) for the `configulator` command.
- [Require a setting](https://github.com/USA-RedDragon/configulator-rs/blob/16bfa9d0a2185e20563a9b0562b45a9500d67bb4/docs/guides/required-settings.md) for a secret that must be present.
<!-- /docgen:include -->
