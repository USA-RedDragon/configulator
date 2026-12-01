# Your first config

In this step you write a config struct, generate its loader, and run a program that reads defaults, a YAML file, environment variables and flags.

## What you build

You write one config struct. Each field has a name, an optional default and a description, and some fields are marked required or secret. The generator turns the struct into the loader. The program then builds a loader, turns on the file layer, the environment layer and the flags, and loads.

Run it four ways and the same field takes its value from a different layer each time:

1. With nothing set, a field has its default.
2. A key in the config file replaces the default.
3. An environment variable with the program's prefix replaces the file.
4. A command-line flag replaces everything below it.

A required field that no layer sets makes the load fail, and a file named explicitly that does not exist is an error. The report that the program prints says where each value came from. See [Layers and precedence](../concepts/layers.md) for the rules and [Names of keys, variables and flags](../concepts/naming.md) for how names are built.

## Go

The code and every output below come from the program in `v2/examples/guides/firstconfig`.

### Write the struct

The struct has one field for each setting. Tags give each field a name, a default and a description:

<!-- docgen:code file=v2/examples/guides/firstconfig/main.go symbol=Config -->
```go
type Config struct {
	LogLevel string        `name:"log-level" default:"info" description:"log level: debug, info, warn or error"`
	Timeout  time.Duration `name:"timeout" default:"30s" description:"request timeout"`
	HTTP     HTTP          `name:"http"`
	DB       DB            `name:"db"`
}
```
<!-- /docgen:code -->

<!-- docgen:code file=v2/examples/guides/firstconfig/main.go symbol=HTTP -->
```go
type HTTP struct {
	Host string `name:"host" default:"localhost" description:"listen address"`
	Port uint16 `name:"port" short:"p" default:"8080" description:"listen port"`
}
```
<!-- /docgen:code -->

<!-- docgen:code file=v2/examples/guides/firstconfig/main.go symbol=DB -->
```go
type DB struct {
	URL string `name:"url" required:"true" secret:"true" description:"database URL"`
}
```
<!-- /docgen:code -->

- `name` is the key in the file, the base of the environment variable and the flag.
- `default` is the value when no other layer sets the field. The generator checks it against the field type.
- `short:"p"` gives `http.port` a one-letter flag.
- `required:"true"` makes `Load` fail when nothing sets `db.url`.
- `secret:"true"` hides the value when the config is printed.

The config type needs a `Validate` method. `Load` calls it after every layer is applied:

<!-- docgen:code file=v2/examples/guides/firstconfig/main.go symbol=Config.Validate -->
```go
func (c Config) Validate() error { return nil }
```
<!-- /docgen:code -->

### Generate the loader

The file starts with a `go:generate` line:

<!-- docgen:code file=v2/examples/guides/firstconfig/main.go region=generate -->
```go
//go:generate go tool configulator -type Config
//go:generate go tool configulator -type Config -markdown -markdown-file README.md -env-prefix MYAPP_
//go:generate go tool configulator -type Config -sample -sample-file config.example.yaml
```
<!-- /docgen:code -->

Run it in the package directory:

```sh
go generate ./...
```

It writes `config_configulator.go` next to the struct. Commit that file. It has `ConfigSchema`, `ConfigPFlagHooks` and a `PrintConfig` method, and it uses no reflection at run time. Run `go generate` again after every change to the struct. See [How the generator works](../concepts/generator.md).

### Load the config

`run` adds the environment layer, the file layer and the flags, then loads:

<!-- docgen:code file=v2/examples/guides/firstconfig/main.go symbol=run -->
```go
func run(args []string, getenv configulator.Getenv, out io.Writer) error {
	fs := pflag.NewFlagSet("firstconfig", pflag.ContinueOnError)
	c := configulator.New(ConfigSchema()).
		WithEnvironmentVariables(&configulator.EnvironmentVariableOptions{Prefix: "MYAPP_", Separator: "_"}).
		WithFile(&configulator.FileOptions{
			Search:   []string{"config.yaml"},
			Decoders: configulator.Decoders{".yaml": yaml.Unmarshal},
		}).
		WithEnviron(getenv)
	cpflag.Bind(c, fs, ConfigPFlagHooks(), nil)
	if err := fs.Parse(args); err != nil {
		return err
	}
	cfg, err := c.Load()
	if err != nil {
		return err
	}
	fmt.Fprint(out, cfg.PrintConfig())
	rep := c.Report()
	for _, p := range rep.Paths() {
		o, _ := rep.Origin(p)
		fmt.Fprintf(out, "%-10s %-8s %s\n", p, o.Layer, o.Detail)
	}
	return nil
}
```
<!-- /docgen:code -->

- `WithEnvironmentVariables` turns on the environment layer. The prefix `MYAPP_` goes before every variable name.
- `WithFile` turns on the file layer. A missing file in `Search` is not an error. The decoder for `.yaml` is `yaml.Unmarshal`.
- `cpflag.Bind` adds a flag for each field and a `--config` flag, and applies the flags that are on the command line.
- `Load` applies the layers in order and calls `Validate`.
- `Report` says where each value came from.

### Run it

The program reads this file from its directory:

<!-- docgen:code file=v2/examples/guides/firstconfig/config.yaml -->
```yaml
log-level: debug
db:
  url: postgres://alice:secret@db.example.com/app
```
<!-- /docgen:code -->

With no environment variables and no flags, the defaults and the file give:

<!-- docgen:output exec="cd v2/examples/guides/firstconfig && go run ." -->
```text
log-level = debug
timeout = 30s
http.host = localhost
http.port = 8080
db.url = (redacted)
db.url     file     config.yaml
http.host  default  default tag
http.port  default  default tag
log-level  file     config.yaml
timeout    default  default tag
```
<!-- /docgen:output -->

The secret `db.url` is shown as `(redacted)`. The last lines are the report: each key with the layer that set it and the file, variable or flag.

An environment variable overrides the file and the defaults. `http.port` is `MYAPP_HTTP_PORT`:

<!-- docgen:output exec="cd v2/examples/guides/firstconfig && MYAPP_HTTP_PORT=9001 MYAPP_HTTP_HOST=example.com go run ." -->
```text
log-level = debug
timeout = 30s
http.host = example.com
http.port = 9001
db.url = (redacted)
db.url     file     config.yaml
http.host  env      MYAPP_HTTP_HOST
http.port  env      MYAPP_HTTP_PORT
log-level  file     config.yaml
timeout    default  default tag
```
<!-- /docgen:output -->

A flag overrides everything. The flag `-p` is the shorthand of `--http.port`:

<!-- docgen:output exec="cd v2/examples/guides/firstconfig && MYAPP_HTTP_PORT=9001 go run . -p 9100 --log-level warn" -->
```text
log-level = warn
timeout = 30s
http.host = localhost
http.port = 9100
db.url = (redacted)
db.url     file     config.yaml
http.host  default  default tag
http.port  cli      --http.port
log-level  cli      --log-level
timeout    default  default tag
```
<!-- /docgen:output -->

`--config` names another file. An explicit file must exist:

<!-- docgen:output exec="cd v2/examples/guides/firstconfig && go run . --config missing.yaml" exit=1 -->
```text
config file missing.yaml: stat missing.yaml: no such file or directory
exit status 1
```
<!-- /docgen:output -->

Leaving out the required `db.url` is an error. An empty file, here `/dev/null`, sets nothing, so no layer supplies `db.url`:

<!-- docgen:output exec="cd v2/examples/guides/firstconfig && go run . --config /dev/null" exit=1 -->
```text
db.url: required but not set by any layer
exit status 1
```
<!-- /docgen:output -->

### How the layers decide

From lowest priority to highest, a field takes its value from the default, the file, the environment, then the flags. See [Layers and precedence](../concepts/layers.md) for the merge rules.

### Next

[Generated docs](03-generated-docs.md) writes the README table and an example config from the same struct.

<!-- docgen:include repo=rust file=docs/start/02-first-config.md section=Rust level=2 -->
## Rust

### Declare the config

Derive `Config` on a struct. Each field has a `name`, a `default` and a `description`, and a field that holds a struct is marked `nested`. The [attribute reference](../reference/rust/attributes.md) lists the rest.

```rust
#[derive(Config, Debug)]
pub struct StartConfig {
    #[configulator(
        name = "log-level",
        default = "info",
        description = "log level: debug, info, warn or error"
    )]
    pub log_level: String,

    #[configulator(name = "http", nested)]
    pub http: StartHttp,
}
```

```rust
#[derive(Config, Debug)]
pub struct StartHttp {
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

`load` runs `Validate` after the layers merge, so the struct needs an implementation. Return `Ok(())` when there is nothing to check:

```rust
impl Validate for StartConfig {
    fn validate(&self) -> Result<(), Box<dyn std::error::Error + Send + Sync>> {
        match self.log_level.as_str() {
            "debug" | "info" | "warn" | "error" => Ok(()),
            other => Err(format!("invalid log level {other:?}").into()),
        }
    }
}
```

A default is parsed when the config loads, not when the program compiles. The `port` default `8080` becomes a `u16` on each load.

The config file is plain YAML. It sets two keys and leaves the rest to the defaults:

```yaml
log-level: debug
http:
  port: 9000
```

### Build the loader and load

Turn on each layer with a `with_` method, then call a `load` method. `load_with_report` returns the config and a `Report` of where each value came from:

```rust
let result = Configulator::<StartConfig>::new()
    .with_file(match case.as_str() {
        "defaults" => file("docs-examples/missing.yaml", false),
        "missing" => file("docs-examples/missing.yaml", true),
        _ => file("docs-examples/first-config.yaml", false),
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
    .load_with_report();
```

The program takes a case name so that each run below sets its own environment variables and arguments through the `testing` feature. A real program leaves out `with_env_vars` and `with_cli_args`, and the loader reads the process environment and arguments. With `with_cli_flags` set in a test, always call `with_cli_args`, or the loader parses the test harness's own arguments.

Match the result. `CLIError` gets its own arm, and the catch-all arm is required because `ConfigulatorError` is `#[non_exhaustive]`:

```rust
let (config, report) = match result {
    Ok(loaded) => loaded,
    Err(ConfigulatorError::CLIError(e)) => e.exit(),
    Err(e) => {
        println!("error: {e}");
        return;
    }
};
```

Then use the config:

```rust
print!("{}", config.print_config());
```

`print_config` prints one `path = value` line for each field, and shows a `secret` field as `(redacted)`. Log it at startup instead of writing out the fields by hand.

### Run it

With no file, no variables and no flags, every field has its default:

```text
log-level = info
http.host = localhost
http.port = 8080
```

A search path that does not exist is skipped. With `first-config.yaml` found, the file sets `log-level` and `http.port`:

```text
log-level = debug
http.host = localhost
http.port = 9000
```

An environment variable beats the file. `MYAPP_LOG_LEVEL=warn` replaces `debug`:

```text
log-level = warn
http.host = localhost
http.port = 9000
```

A flag beats the environment. `--log-level error` replaces `warn`:

```text
log-level = error
http.host = localhost
http.port = 9000
```

Each layer replaces only the keys it sets. `http.port` stays `9000` from the file through all of these runs.

### Where each value came from

The `Report` names the layer and the detail of each key. The detail is `default tag`, the file path, the variable name or the flag:

```rust
for path in report.paths() {
    if let Some(origin) = report.origin(path) {
        println!("{path}: {} ({})", origin.layer, origin.detail);
    }
}
```

```text
log-level = error
http.host = localhost
http.port = 9000
http.host: default (default tag)
http.port: file (docs-examples/first-config.yaml)
log-level: cli (--log-level)
```

### Handle `--help` and errors

`--help` and a bad flag come back from `load` as `ConfigulatorError::CLIError`. Call `e.exit()` on it. It prints the help or the usage error and exits with the status that clap picks, which is 0 for `--help`. Without that arm, `--help` would print as an error and exit 1.

```text
Usage: start-first-config [OPTIONS]

Options:
  -c, --config <config>        config file [default: docs-examples/first-config.yaml]
      --log-level <log-level>  log level: debug, info, warn or error [default: info]
      --http.host <http.host>  address to listen on [default: localhost]
      --http.port <http.port>  port to listen on [default: 8080]
  -h, --help                   Print help
```

### Rust pitfalls

**A missing explicit config file is an error.** Search paths are skipped when they do not exist. A file named by `FileOptions::explicit`, or by `--config`, must exist:

```text
error: config file docs-examples/missing.yaml: No such file or directory (os error 2)
```

**A required field with no value stops the load.** Every layer is checked, and the error names the key. The next run uses a struct whose `db.url` is `required`:

```rust
#[derive(Config, Debug)]
pub struct StartDb {
    #[configulator(name = "url", required, secret, description = "database URL")]
    pub url: String,
}
```

```text
error: db.url: required but not set by any layer
```

**A failed load returns no config.** The result is `Result<C, ConfigulatorError>`, so the defaults and the layers that did load are not available on the error path. Handle the error or exit.

### Related pages

- [Builder methods](../reference/rust/builder.md)
- [Errors](../reference/rust/errors.md)
- [Derive attributes](../reference/rust/attributes.md)
- [Generated docs](https://github.com/USA-RedDragon/configulator-rs/blob/16bfa9d0a2185e20563a9b0562b45a9500d67bb4/docs/start/03-generated-docs.md)
<!-- /docgen:include -->
