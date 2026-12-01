# Migrate from another config loader

This guide moves an application from a hand-written loader to configulator without changing the names its users already rely on: the environment variables, the flags and the config file keys. Libraries that keep values in a string-keyed store and read them back with calls such as `GetInt("http.port")` follow the same steps, since the fields, names and layers are the same ones.

## Inventory the old loader

Before changing code, write down what the old loader accepts. The new loader must accept the same inputs.

- **Keys and names.** Every setting, with its config file key, its environment variable and its flag.
- **Environment prefix and separator.** The text before every variable name, and the text that joins nested levels. For `http.port` with prefix `MYAPP_`, a separator of `__` gives `MYAPP_HTTP__PORT` and a separator of `_` gives `MYAPP_HTTP_PORT`.
- **The config file path variable.** The variable or flag that names the file, and whether a missing file is an error.
- **Defaults.** Where each default is set, in code or in a flag declaration.
- **Zero values.** Settings where `0`, an empty string or `false` is a meaningful value, and how the old loader treats them.

Then move each default and each description onto the field in the config struct, and generate the loader from the struct.

## Keep names stable

Environment names are the prefix, then each level of the key uppercased with `-` turned into `_`, joined by the separator. The prefix and the separator are used exactly as written. A key with no nesting, such as `log-level`, is `MYAPP_LOG_LEVEL` with either separator. A field whose variable name does not follow the pattern can name its variable explicitly. [Names of keys, variables and flags](../concepts/naming.md) has the full rules.

Set the prefix and the separator explicitly to the spelling your users already have instead of relying on the defaults. Flags are named like the keys, with `.` between levels, as in `--http.port`, and the flag separator can be changed to give `--http-port` instead.

The config file path keeps working through two inputs: a flag, and, if the old loader had one, a variable that the program reads and passes as the explicit path. An explicit file must exist, and the search list is ignored while it is set.

## Behaviors that change

The two loaders match for ordinary input. They differ where a hand-written loader has to infer whether a value was set. The new loader applies a key from a layer when that layer provides the key, whatever the value is, as the [specification](../concepts/spec.md) requires.

- **Explicit zeros stick.** A hand-rolled merge often treats `0`, `""` and `false` in the file as "not set" and keeps the default. The new loader applies them.
- **A flag equal to the default still wins.** An old loader that compares a flag with its default to tell whether it was passed lets a lower layer override a flag that was passed. The new loader asks the flag parser whether the flag was given.
- **Null is absent.** A `null` in a config file is the same as leaving the key out.
- **Lists replace.** A list set by a higher layer replaces the lower layer's list. It is never appended to.
- **Empty environment values are present.** An empty variable is set to the empty string, an empty list or a parse error for a number.

## Bugs that hand-rolled loaders hide

- **A bad number is an error.** Old loaders often drop the conversion error and set the value to `0`. The new loader reports an error that names the key, the value and the variable.
- **A missing config file that was asked for is an error.** Old loaders often ignore every read error, including the path the operator passed. The new loader fails when an explicit file cannot be read, and skips only a missing path from the search list.
- **Booleans use one parser.** An old loader may accept only the exact text `true`. The new loader uses one parser for every layer, and it accepts `1` as true.

A deployment that relied on one of these quirks now gets the value it set. Check each against what your users depend on before you ship.

## Verify the migration

1. Put the old loader's test inputs in a table and run it through both loaders. Compare the output, which is what the two example programs do.
2. Check that every old environment variable still sets its field. A variable that matches no key is not an error, so a changed separator is silent.
3. Check each explicit zero and each empty value from your real deployments.
4. Check that the file path variable and flag still select the file, and that a missing explicit file fails.
5. Check an invalid number, an invalid boolean and an unreadable file, and confirm each fails with a message that names the input.
6. Keep the old loader until the table passes, then delete it.

## Go

### The loader before

`migrate-before` has no configulator code. It sets the defaults in code, reads `config.yaml` with `yaml.Unmarshal`, then applies environment variables with a `MYAPP_` prefix and a double underscore between levels, then flags from the standard library `flag` package:

<!-- docgen:code file=v2/examples/guides/migrate-before/main.go symbol=load -->
```go
func load(args []string, getenv func(string) (string, bool), readFile func(string) ([]byte, error)) (*Config, error) {
	env := func(name string) string {
		v, _ := getenv(name)
		return v
	}
	cfg := Config{LogLevel: "info", HTTP: HTTP{Host: "localhost", Port: 8080}, Workers: 4, Metrics: true}

	fs := flag.NewFlagSet("myapp", flag.ContinueOnError)
	configPath := fs.String("config", "", "config file")
	logLevel := fs.String("log-level", "info", "log level")
	host := fs.String("http.host", "localhost", "listen address")
	port := fs.Int("http.port", 8080, "listen port")
	workers := fs.Int("workers", 4, "worker count")
	metrics := fs.Bool("metrics", true, "serve metrics")
	if err := fs.Parse(args); err != nil {
		return nil, err
	}

	path := *configPath
	if path == "" {
		path = env("MYAPP_CONFIG")
	}
	if path == "" {
		path = "config.yaml"
	}
	if data, err := readFile(path); err == nil {
		var f Config
		if err := yaml.Unmarshal(data, &f); err != nil {
			return nil, err
		}
		if f.LogLevel != "" {
			cfg.LogLevel = f.LogLevel
		}
		if f.HTTP.Host != "" {
			cfg.HTTP.Host = f.HTTP.Host
		}
		if f.HTTP.Port != 0 {
			cfg.HTTP.Port = f.HTTP.Port
		}
		if f.Workers != 0 {
			cfg.Workers = f.Workers
		}
		if f.Metrics {
			cfg.Metrics = true
		}
	}

	if v := env("MYAPP_LOG_LEVEL"); v != "" {
		cfg.LogLevel = v
	}
	if v := env("MYAPP_HTTP__HOST"); v != "" {
		cfg.HTTP.Host = v
	}
	if v := env("MYAPP_HTTP__PORT"); v != "" {
		cfg.HTTP.Port, _ = strconv.Atoi(v)
	}
	if v := env("MYAPP_WORKERS"); v != "" {
		cfg.Workers, _ = strconv.Atoi(v)
	}
	if v := env("MYAPP_METRICS"); v != "" {
		cfg.Metrics = v == "true"
	}

	if *logLevel != "info" {
		cfg.LogLevel = *logLevel
	}
	if *host != "localhost" {
		cfg.HTTP.Host = *host
	}
	if *port != 8080 {
		cfg.HTTP.Port = *port
	}
	if *workers != 4 {
		cfg.Workers = *workers
	}
	if !*metrics {
		cfg.Metrics = false
	}
	return &cfg, nil
}
```
<!-- /docgen:code -->

Its test injects the environment and the files, the same way the [testing guide](test-config-loading.md) does for configulator:

<!-- docgen:code file=v2/examples/guides/migrate-before/main_test.go symbol=TestLayers -->
```go
func TestLayers(t *testing.T) {
	got := runWith(t,
		[]string{"-log-level=warn"},
		map[string]string{"MYAPP_HTTP__PORT": "9001"},
		map[string]string{"config.yaml": "log-level: debug\nhttp:\n  host: example.com\n  port: 9090\n"})
	want := "log-level = warn\nhttp.host = example.com\nhttp.port = 9001\nworkers = 4\nmetrics = true\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
```
<!-- /docgen:code -->

### The loader after

`migrate-after` declares the same keys as struct tags. Each default moves from a line of code or a flag declaration to a `default:` tag, and each flag description moves to `description:`:

<!-- docgen:code file=v2/examples/guides/migrate-after/main.go symbol=Config -->
```go
type Config struct {
	LogLevel string `name:"log-level" default:"info" description:"log level"`
	HTTP     HTTP   `name:"http"`
	Workers  int    `name:"workers" default:"4" description:"worker count"`
	Metrics  bool   `name:"metrics" default:"true" description:"serve metrics"`
}
```
<!-- /docgen:code -->

<!-- docgen:code file=v2/examples/guides/migrate-after/main.go symbol=HTTP -->
```go
type HTTP struct {
	Host string `name:"host" default:"localhost" description:"listen address"`
	Port uint16 `name:"port" default:"8080" description:"listen port"`
}
```
<!-- /docgen:code -->

`go generate` writes `config_configulator.go` from the struct. The loading function then wires the layers:

<!-- docgen:code file=v2/examples/guides/migrate-after/main.go region=load -->
```go
func load(args []string, getenv configulator.Getenv, readFile func(string) ([]byte, error)) (*Config, error) {
	files := &configulator.FileOptions{
		Search:   []string{"config.yaml"},
		Decoders: configulator.Decoders{".yaml": yaml.Unmarshal, ".yml": yaml.Unmarshal},
	}
	if path, ok := getenv("MYAPP_CONFIG"); ok && path != "" {
		files.Explicit = path
	}
	c := configulator.New(ConfigSchema()).
		WithEnvironmentVariables(&configulator.EnvironmentVariableOptions{Prefix: "MYAPP_", Separator: "__"}).
		WithFile(files).
		WithEnviron(getenv).
		WithReadFile(readFile)

	fs := flag.NewFlagSet("myapp", flag.ContinueOnError)
	cstd.Bind(c, fs, ConfigStdFlagHooks(), nil)
	if err := fs.Parse(args); err != nil {
		return nil, err
	}
	return c.Load()
}
```
<!-- /docgen:code -->

### Same inputs, same result

Both programs get the same environment, flags and file. The file sets `log-level` and `http.port`, the environment sets the port again and a flag sets the log level:

<!-- docgen:output exec="cd v2/examples/guides/migrate-before && MYAPP_HTTP__PORT=9001 go run . -log-level=warn" -->
```text
log-level = warn
http.host = localhost
http.port = 9001
workers = 4
metrics = true
```
<!-- /docgen:output -->

<!-- docgen:output exec="cd v2/examples/guides/migrate-after && MYAPP_HTTP__PORT=9001 go run . -log-level=warn" -->
```text
log-level = warn
http.host = localhost
http.port = 9001
workers = 4
metrics = true
```
<!-- /docgen:output -->

The order is the same in both: defaults, file, environment, flags. See [Layers and precedence](../concepts/layers.md).

### The environment separator

The separator defaults to `_` since v2.4.0 and was `__` before. Set `Separator` explicitly to the spelling your users already have, as `migrate-after` does with `Separator: "__"`. A field whose variable name does not follow the pattern can set its part with an `env:"NAME"` tag.

### The config file path variable

The `-config` flag comes from the flag adapter, and the variable sets `FileOptions.Explicit`. The loading function sets it only when the variable is not empty:

<!-- docgen:output exec="cd v2/examples/guides/migrate-after && MYAPP_CONFIG=config-zero.yaml go run ." -->
```text
log-level = info
http.host = localhost
http.port = 8080
workers = 0
metrics = false
```
<!-- /docgen:output -->

### Where the results differ

With `workers: 0` and `metrics: false` in the file, the old loader keeps the defaults:

<!-- docgen:output exec="cd v2/examples/guides/migrate-before && go run . -config config-zero.yaml" -->
```text
log-level = info
http.host = localhost
http.port = 8080
workers = 4
metrics = true
```
<!-- /docgen:output -->

The new loader applies them:

<!-- docgen:output exec="cd v2/examples/guides/migrate-after && go run . -config config-zero.yaml" -->
```text
log-level = info
http.host = localhost
http.port = 8080
workers = 0
metrics = false
```
<!-- /docgen:output -->

The old loader compares each flag with its default to tell whether it was passed, so `-http.port=8080` does not override `MYAPP_HTTP__PORT=9001`:

<!-- docgen:output exec="cd v2/examples/guides/migrate-before && MYAPP_HTTP__PORT=9001 go run . -http.port=8080" -->
```text
log-level = debug
http.host = localhost
http.port = 9001
workers = 4
metrics = true
```
<!-- /docgen:output -->

<!-- docgen:output exec="cd v2/examples/guides/migrate-after && MYAPP_HTTP__PORT=9001 go run . -http.port=8080" -->
```text
log-level = debug
http.host = localhost
http.port = 8080
workers = 4
metrics = true
```
<!-- /docgen:output -->

The old loader drops the error from `strconv.Atoi` and sets the port to `0`:

<!-- docgen:output exec="cd v2/examples/guides/migrate-before && MYAPP_HTTP__PORT=abc go run ." -->
```text
log-level = debug
http.host = localhost
http.port = 0
workers = 4
metrics = true
```
<!-- /docgen:output -->

The new loader returns a `ParseError` that names the key, the value and the variable:

<!-- docgen:output exec="cd v2/examples/guides/migrate-after && env MYAPP_HTTP__PORT=abc go run ." exit=1 -->
```text
http.port: cannot parse "abc" from MYAPP_HTTP__PORT: strconv.ParseUint: parsing "abc": invalid syntax
exit status 1
```
<!-- /docgen:output -->

The old loader ignores every read error, including a path given with `-config`:

<!-- docgen:output exec="cd v2/examples/guides/migrate-before && go run . -config absent.yaml" -->
```text
log-level = info
http.host = localhost
http.port = 8080
workers = 4
metrics = true
```
<!-- /docgen:output -->

<!-- docgen:output exec="cd v2/examples/guides/migrate-after && go run . -config absent.yaml" exit=1 -->
```text
config file absent.yaml: open absent.yaml: no such file or directory
exit status 1
```
<!-- /docgen:output -->

The old loader sets a boolean to true only for the exact text `true`, so `MYAPP_METRICS=1` turns metrics off. The new loader accepts `1` as true:

<!-- docgen:output exec="cd v2/examples/guides/migrate-before && MYAPP_METRICS=1 go run ." -->
```text
log-level = debug
http.host = localhost
http.port = 9090
workers = 4
metrics = false
```
<!-- /docgen:output -->

<!-- docgen:output exec="cd v2/examples/guides/migrate-after && MYAPP_METRICS=1 go run ." -->
```text
log-level = debug
http.host = localhost
http.port = 9090
workers = 4
metrics = true
```
<!-- /docgen:output -->

### Go pitfalls

- **A wrong separator is silent.** With the `__` separator, `MYAPP_HTTP_PORT` sets nothing, and the port stays at the file's value:

<!-- docgen:output exec="cd v2/examples/guides/migrate-after && MYAPP_HTTP_PORT=9001 go run ." -->
```text
log-level = debug
http.host = localhost
http.port = 9090
workers = 4
metrics = true
```
<!-- /docgen:output -->

  If an upgrade to v2.4.0 or later changes names, this is the cause. Set `Separator` as in the example.
- **The prefix must be uppercase and is used as written.** `Prefix: "MYAPP_"` includes the trailing underscore. A lowercase prefix is a `BadEnvOptionsError`.
- **The flag separator is an option of the flag package.** `&std.Options{Separator: "-"}` passed to `Bind` gives `-http-port` instead of `-http.port`.

### Related pages

- [Test code that loads config](test-config-loading.md)
- [Layers and precedence](../concepts/layers.md)
- [Names of keys, variables and flags](../concepts/naming.md)
- [Load a config file](load-a-config-file.md)
- [Command-line flags](command-line-flags.md)
- [Errors](../reference/go/errors.md)

<!-- docgen:include repo=rust file=docs/guides/migrate.md section=Rust level=2 -->
## Rust

### 1. The loader before, with clap

A clap program with `#[derive(Parser)]` reads each setting from a flag, then from its `env = "..."` variable, then from the default. It has no config file layer, and its variable names follow one pattern: the prefix `MYAPP_`, with `__` between nested levels:

```rust
pub mod clap_before {
    use clap::{ArgAction, Parser};

    #[derive(Parser, Debug)]
    pub struct Args {
        #[arg(long, env = "MYAPP_LOG_LEVEL", default_value = "info")]
        pub log_level: String,

        #[arg(
            long = "http-host",
            env = "MYAPP_HTTP__HOST",
            default_value = "localhost"
        )]
        pub http_host: String,

        #[arg(long = "http-port", env = "MYAPP_HTTP__PORT", default_value_t = 8080)]
        pub http_port: u16,

        #[arg(long, env = "MYAPP_WORKERS", default_value_t = 4)]
        pub workers: u32,

        #[arg(long, env = "MYAPP_METRICS", action = ArgAction::Set, default_value_t = true)]
        pub metrics: bool,

        #[arg(long = "database-url", env = "MYAPP_DATABASE_URL", default_value = "")]
        pub dsn: String,
    }
}
```

### 2. The loader before, with figment

A figment or envy-style loader merges serialized defaults, a YAML file and the environment into a struct that derives `Deserialize`. The prefix is `MYAPP_` and `__` splits nested levels, and two variables are renamed by hand:

```rust
pub mod figment_before {
    use figment::providers::{Env, Format, Serialized, Yaml};
    use figment::Figment;
    use serde::{Deserialize, Serialize};

    #[derive(Serialize, Deserialize, Debug)]
    pub struct Settings {
        #[serde(rename = "log-level")]
        pub log_level: String,
        pub http: Endpoint,
        pub workers: u32,
        pub metrics: bool,
        pub dsn: String,
    }

    #[derive(Serialize, Deserialize, Debug)]
    pub struct Endpoint {
        pub host: String,
        pub port: u16,
    }

    impl Default for Settings {
        fn default() -> Self {
            Settings {
                log_level: "info".into(),
                http: Endpoint {
                    host: "localhost".into(),
                    port: 8080,
                },
                workers: 4,
                metrics: true,
                dsn: String::new(),
            }
        }
    }

    pub fn load(path: &str) -> Result<Settings, Box<figment::Error>> {
        Figment::from(Serialized::defaults(Settings::default()))
            .merge(Yaml::file(path))
            .merge(
                Env::prefixed("MYAPP_")
                    .map(|key| match key.as_str() {
                        "database_url" => "dsn".into(),
                        "log_level" => "log-level".into(),
                        _ => key.into(),
                    })
                    .split("__"),
            )
            .extract()
            .map_err(Box::new)
    }
}
```

### 3. The loader after

The struct declares the same keys. Each default moves from `default_value`, `Default` or a `.merge` call to a `default` attribute, and each description moves to `description`. A variable that does not follow the pattern gets `env = "..."`. A flag that does not follow the pattern gets `flag = "..."`:

```rust
#[derive(Config, Debug)]
pub struct Settings {
    #[configulator(name = "log-level", default = "info", description = "log level")]
    pub log_level: String,

    #[configulator(name = "http", nested)]
    pub http: Endpoint,

    #[configulator(name = "workers", default = "4", description = "worker count")]
    pub workers: u32,

    #[configulator(name = "metrics", default = "true", description = "serve metrics")]
    pub metrics: bool,

    #[configulator(
        name = "dsn",
        env = "DATABASE_URL",
        flag = "database-url",
        secret,
        description = "database URL"
    )]
    pub dsn: String,
}
```

```rust
#[derive(Config, Debug)]
pub struct Endpoint {
    #[configulator(name = "host", default = "localhost", description = "listen address")]
    pub host: String,

    #[configulator(name = "port", default = "8080", description = "listen port")]
    pub port: u16,
}
```

The loader sets the prefix and the separator to what the old code produced, and the flag separator to `-` so that `--http-port` keeps working:

```rust
/// The old environment names and flag names, kept as they were.
pub fn configure(config_path: Option<String>) -> Configulator<Settings> {
    let loader = serde_loader(|s| serde_yaml_ng::from_str(s));
    let file = match config_path {
        Some(path) => FileOptions {
            explicit: Some(path.into()),
            ..FileOptions::new(loader)
        },
        None => FileOptions {
            paths: vec!["config.yaml".into()],
            ..FileOptions::new(loader)
        },
    };
    Configulator::<Settings>::new()
        .with_file(file)
        .with_environment_variables(EnvironmentVariableOptions {
            prefix: "MYAPP_".into(),
            separator: "__".into(),
        })
        .with_cli_flags(CLIFlagOptions {
            separator: "-".into(),
        })
}

/// The path in `MYAPP_CONFIG`, when it is set and not empty.
pub fn config_path(lookup: impl Fn(&str) -> Option<String>) -> Option<String> {
    lookup("MYAPP_CONFIG").filter(|path| !path.is_empty())
}
```

### 4. Keep the names

An environment name is the prefix as given, then each level uppercased with `-` as `_`, joined by the separator. Set `prefix` and `separator` to the old spelling instead of relying on the defaults. An empty separator means `_`, and it was `__` before 0.3.0.

`env = "NAME"` replaces one level of the name, not the whole name. The prefix is still added, so `env = "DATABASE_URL"` on the field `dsn` is `MYAPP_DATABASE_URL`. A variable that has no `MYAPP_` prefix cannot be named by an attribute. Rename it in the deployment, or read it yourself.

The table that the loader accepts, from the struct:

| Key         | Type    | Default     | Environment          | Flag             | Description           |
|-------------|---------|-------------|----------------------|------------------|-----------------------|
| `log-level` | string  | `info`      | `MYAPP_LOG_LEVEL`    | `--log-level`    | log level             |
| `http.host` | string  | `localhost` | `MYAPP_HTTP__HOST`   | `--http-host`    | listen address        |
| `http.port` | integer | `8080`      | `MYAPP_HTTP__PORT`   | `--http-port`    | listen port           |
| `workers`   | integer | `4`         | `MYAPP_WORKERS`      | `--workers`      | worker count          |
| `metrics`   | boolean | `true`      | `MYAPP_METRICS`      | `--metrics`      | serve metrics         |
| `dsn`       | string  |             | `MYAPP_DATABASE_URL` | `--database-url` | database URL (secret) |

### 5. The config file path variable

There is no built-in variable for the path of the config file. The old app read `MYAPP_CONFIG`, so the new one reads it too and passes the value as `FileOptions::explicit`. An explicit file must exist, and the search paths are not tried while it is set. `config_path` ignores an empty value:

```text
log-level = debug
http.host = example.com
http.port = 9090
workers = 4
metrics = true
dsn = (redacted)
```

A path that does not exist is an error:

```text
config file absent.yaml: No such file or directory (os error 2)
```

### 6. Same inputs, same result

The file sets `log-level`, `http.host` and `http.port`, and the environment sets the port again. The figment loader and the configulator loader give the same values:

```text
log-level = debug
http.host = example.com
http.port = 9001
workers = 4
metrics = true
dsn = (redacted)
```

```text
log-level = debug
http.host = example.com
http.port = 9001
workers = 4
metrics = true
dsn = (redacted)
```

The test sets every old variable name, loads the old file, and checks the path variable. Keep it until the old loader is gone:

```rust
#[test]
fn every_old_env_name_still_works() {
    let old_names = vars(&[
        ("MYAPP_LOG_LEVEL", "warn"),
        ("MYAPP_HTTP__HOST", "example.com"),
        ("MYAPP_HTTP__PORT", "9001"),
        ("MYAPP_WORKERS", "2"),
        ("MYAPP_METRICS", "0"),
        ("MYAPP_DATABASE_URL", "postgres://bob@db.example.com/app"),
    ]);
    let config = configure(None)
        .with_env_vars(old_names)
        .with_cli_args(vec![])
        .load_without_validation()
        .unwrap();

    assert_eq!(config.log_level, "warn");
    assert_eq!(config.http.host, "example.com");
    assert_eq!(config.http.port, 9001);
    assert_eq!(config.workers, 2);
    assert!(!config.metrics);
    assert_eq!(config.dsn, "postgres://bob@db.example.com/app");
}
```

```rust
#[test]
fn the_old_config_file_still_loads() {
    let config = configure(Some(data("migrate.yaml")))
        .with_env_vars(vars(&[]))
        .with_cli_args(vec![])
        .load_without_validation()
        .unwrap();
    assert_eq!(config.log_level, "debug");
    assert_eq!(config.http.host, "example.com");
    assert_eq!(config.http.port, 9090);
}
```

```rust
#[test]
fn the_path_variable_picks_the_file() {
    let env = vars(&[("MYAPP_CONFIG", &data("migrate.yaml"))]);
    let path = config_path(|name| env.get(name).cloned());
    let config = configure(path)
        .with_env_vars(env)
        .with_cli_args(vec![])
        .load_without_validation()
        .unwrap();
    assert_eq!(config.http.port, 9090);
}

#[test]
fn a_missing_file_named_by_the_variable_fails() {
    let env = vars(&[("MYAPP_CONFIG", "absent.yaml")]);
    let path = config_path(|name| env.get(name).cloned());
    let err = configure(path)
        .with_env_vars(env)
        .with_cli_args(vec![])
        .load_without_validation()
        .unwrap_err();
    assert!(matches!(err, ConfigulatorError::ExplicitFileError { .. }));
}
```

### 7. Behavior that changes

**Explicit zeros stick.** `workers: 0` and `metrics: false` in the file are applied, whatever the default is:

```rust
#[test]
fn explicit_zeros_stick() {
    let config = configure(Some(data("migrate-zero.yaml")))
        .with_env_vars(vars(&[]))
        .with_cli_args(vec![])
        .load_without_validation()
        .unwrap();
    assert_eq!(config.workers, 0);
    assert!(!config.metrics);
}
```

**Unknown keys are an error.** figment loads the file and ignores a key that no field has. configulator fails with the full path of the key, unless the struct has `allow_unknown_fields`. With `log-levle` in the file:

```text
log-level = info
http.host = localhost
http.port = 8080
workers = 4
metrics = true
dsn = (redacted)
```

```text
decoding docs-examples/data/migrate-unknown.yaml: log-levle: unknown field `log-levle`, expected one of `log-level`, `http`, `workers`, `metrics`, `dsn`
```

**File types are strict.** A quoted number is an error. `http.port: "81"` is a string, and there is no conversion:

```text
decoding docs-examples/data/migrate-quoted.yaml: http.port: invalid type: string "81", expected an integer at line 2 column 9
```

**Bool spellings.** The environment, flags and defaults accept `1`, `t`, `T`, `TRUE`, `true`, `True`, `0`, `f`, `F`, `FALSE`, `false` and `False`. The old clap loader accepts only `true` and `false`:

```text
error: invalid value '0' for '--metrics <METRICS>'
  [possible values: true, false]
```

```text
log-level = info
http.host = localhost
http.port = 8080
workers = 4
metrics = false
dsn = (redacted)
```

```rust
#[test]
fn bool_spellings_and_flag_values() {
    for (text, want) in [
        ("1", true),
        ("t", true),
        ("TRUE", true),
        ("0", false),
        ("False", false),
    ] {
        let config = configure(None)
            .with_env_vars(vars(&[("MYAPP_METRICS", text)]))
            .with_cli_args(vec![])
            .load_without_validation()
            .unwrap();
        assert_eq!(config.metrics, want, "{text}");
    }
    let config = configure(None)
        .with_env_vars(vars(&[]))
        .with_cli_args(vec!["--metrics=false".into()])
        .load_without_validation()
        .unwrap();
    assert!(!config.metrics);
}
```

**`--flag=false`.** A bool flag takes a value only with `=`. `--metrics` sets true and `--metrics=false` sets false. `--metrics false` leaves `false` as the next argument, so a bool flag never swallows a subcommand. A clap field with `ArgAction::Set` took `--metrics false`, so change those calls to `--metrics=false`:

```text
log-level = info
http.host = localhost
http.port = 8080
workers = 4
metrics = false
dsn = (redacted)
```

**Lists replace.** A list from a higher layer replaces the list of a lower one, and an environment value splits on `,`:

```rust
#[test]
fn a_list_from_a_higher_layer_replaces_the_lower_one() {
    let config = configulator::Configulator::<Labels>::new()
        .with_environment_variables(configulator::EnvironmentVariableOptions {
            prefix: "MYAPP_".into(),
            separator: "__".into(),
        })
        .with_env_vars(vars(&[("MYAPP_TAGS", "a,b")]))
        .load_without_validation()
        .unwrap();
    assert_eq!(config.tags, ["a", "b"]);
}
```

**A bad number is an error.** The error names the key, the value and the variable:

```text
http.port: cannot parse "abc" from MYAPP_HTTP__PORT: invalid digit found in string
```

### Pitfalls

**A wrong separator is silent.** A variable that matches no field is not an error. With the separator `__`, `MYAPP_HTTP_PORT` sets nothing:

```rust
#[test]
fn a_wrong_separator_is_silent() {
    let config = configure(None)
        .with_env_vars(vars(&[("MYAPP_HTTP_PORT", "9001")]))
        .with_cli_args(vec![])
        .load_without_validation()
        .unwrap();
    assert_eq!(config.http.port, 8080);
}
```

```text
log-level = info
http.host = localhost
http.port = 8080
workers = 4
metrics = true
dsn = (redacted)
```

**The flag separator.** The separator here is `-`, so the flags are `--http-port` and the old spelling `--http.port` is an error. Set `CLIFlagOptions::separator` to what the old flags used:

```text
error: unexpected argument '--http.port' found

  tip: a similar argument exists: '--http-port'

Usage: migrate --http-port <http-port>

For more information, try '--help'.
```

**The prefix must be uppercase and include its trailing separator.** `prefix: "MYAPP_".into()` is correct. A lowercase prefix is `BadEnvOptions`; see [Handle load errors](https://github.com/USA-RedDragon/configulator-rs/blob/16bfa9d0a2185e20563a9b0562b45a9500d67bb4/docs/guides/load-errors.md).

### Related

- [Test code that loads config](https://github.com/USA-RedDragon/configulator-rs/blob/16bfa9d0a2185e20563a9b0562b45a9500d67bb4/docs/guides/test-config-loading.md)
- [Handle load errors](https://github.com/USA-RedDragon/configulator-rs/blob/16bfa9d0a2185e20563a9b0562b45a9500d67bb4/docs/guides/load-errors.md)
- [Derive attributes](../reference/rust/attributes.md) covers `env` and `flag`.
- [Builder methods](../reference/rust/builder.md)
- [Errors](../reference/rust/errors.md)
<!-- /docgen:include -->
