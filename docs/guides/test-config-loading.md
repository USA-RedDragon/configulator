# Test code that loads config

Tests for config loading need no real files and no changes to the process environment. The loader takes its environment and its arguments as inputs, so a test passes in a map and a few strings and checks the result. This guide covers what to inject, what to assert and the mistakes that make a config test depend on the machine it runs on.

## What to inject

The loader touches the machine in three places: it reads environment variables, the command-line arguments and config files. Inject the environment and the arguments, so that the test owns both. How files are faked depends on the language.

Everything else in the loader is ordinary code, so a test of the loader is an ordinary unit test. It can run in parallel with other tests and leaves nothing behind. Changing the real process environment from a test is the main thing to avoid, because it makes tests depend on each other and on the machine.

## Test the defaults

The defaults layer needs no file and no environment. Ask the config struct for its defaults and compare them with what the fields declare. This test needs no fakes at all. It checks defaults only, so a required field with no default stays empty and reports no error.

## Test the layers

To check precedence, give the test a file and an environment that both set the same key, and set a different key only in the file. The environment value must win for the shared key, and the file value must appear for the other. The layers are the same ones that run in production, in the same order, as described in [Layers and precedence](../concepts/layers.md), so the test exercises the real rules and not a copy of them.

## Assert typed errors

A failed load returns a typed error. Match the type, then check its fields, which say which key and which input failed. Do not compare message text, which can change between releases. The error types and their fields are defined per language, in the language reference.

## Pitfalls

- **Defaults do not check required fields.** Use a full load when a test needs required fields and validation to run.
- **Leaving out the environment injection reads the real environment.** A test that omits it passes on a machine with no `MYAPP_` variables and fails on a developer machine that has some. Build the loader in one helper so the injection cannot be left out.
- **Leaving out the argument injection parses the test runner's own arguments.** Pass the arguments the test wants the loader to see.

## Go

### The program under test

The config has a log level, an HTTP listener and a required, secret database URL:

<!-- docgen:code file=v2/examples/guides/testconfig/main.go symbol=Config -->
```go
type Config struct {
	LogLevel string `name:"log-level" default:"info" description:"log level"`
	HTTP     HTTP   `name:"http"`
	DB       DB     `name:"db"`
}
```
<!-- /docgen:code -->

A `Configulator` takes an environment lookup with `WithEnviron` and a file reader with `WithReadFile`. The loading code is a function that takes the two seams as arguments. `main` passes `os.LookupEnv` and `os.ReadFile`; a test passes fakes:

<!-- docgen:code file=v2/examples/guides/testconfig/main.go region=configure -->
```go
func configure(getenv configulator.Getenv, readFile func(string) ([]byte, error)) *configulator.Configulator[Config] {
	return configulator.New(ConfigSchema()).
		WithEnvironmentVariables(&configulator.EnvironmentVariableOptions{Prefix: "MYAPP_", Separator: "_"}).
		WithFile(&configulator.FileOptions{
			Search:   []string{"config.yaml"},
			Decoders: configulator.Decoders{".yaml": yaml.Unmarshal},
		}).
		WithEnviron(getenv).
		WithReadFile(readFile)
}
```
<!-- /docgen:code -->

`Getenv` is `func(string) (string, bool)`, the same shape as `os.LookupEnv`. The file reader is `func(string) ([]byte, error)`, the same shape as `os.ReadFile`.

With the real environment and file, the program prints the loaded config. The database URL is a secret, so its value is redacted:

<!-- docgen:output exec="cd v2/examples/guides/testconfig && MYAPP_HTTP_PORT=9001 go run ." -->
```text
log-level = debug
http.host = localhost
http.port = 9001
db.url = (redacted)
```
<!-- /docgen:output -->

### Write the fakes

Two small helpers turn maps into the two seams. A path that is not in the map returns `fs.ErrNotExist`, which is how a missing file looks to `os.ReadFile`:

<!-- docgen:code file=v2/examples/guides/testconfig/main_test.go symbol=env -->
```go
func env(vars map[string]string) configulator.Getenv {
	return func(name string) (string, bool) {
		v, ok := vars[name]
		return v, ok
	}
}
```
<!-- /docgen:code -->

<!-- docgen:code file=v2/examples/guides/testconfig/main_test.go symbol=files -->
```go
func files(contents map[string]string) func(string) ([]byte, error) {
	return func(path string) ([]byte, error) {
		s, ok := contents[path]
		if !ok {
			return nil, fs.ErrNotExist
		}
		return []byte(s), nil
	}
}
```
<!-- /docgen:code -->

### Test the defaults

`Default()` returns the config with only the defaults layer applied. It reads no file and no environment:

<!-- docgen:code file=v2/examples/guides/testconfig/main_test.go region=defaults -->
```go
func TestDefaults(t *testing.T) {
	cfg, err := configure(env(nil), files(nil)).Default()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.LogLevel != "info" || cfg.HTTP.Port != 8080 {
		t.Errorf("got %+v", cfg)
	}
}
```
<!-- /docgen:code -->

### Test the layers

The environment wins for `http.port`, and the file supplies `log-level`:

<!-- docgen:code file=v2/examples/guides/testconfig/main_test.go region=layers -->
```go
func TestEnvOverridesFile(t *testing.T) {
	getenv := env(map[string]string{"MYAPP_HTTP_PORT": "9001", "MYAPP_DB_URL": "postgres://bob@db.example.com/app"})
	readFile := files(map[string]string{"config.yaml": "log-level: debug\nhttp:\n  port: 9090\n"})

	cfg, err := configure(getenv, readFile).Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.LogLevel != "debug" {
		t.Errorf("log-level = %q, want the file's debug", cfg.LogLevel)
	}
	if cfg.HTTP.Port != 9001 {
		t.Errorf("http.port = %d, want the environment's 9001", cfg.HTTP.Port)
	}
}
```
<!-- /docgen:code -->

### Match errors by type

`errors.As` picks the error type out of the value `Load` returns:

<!-- docgen:code file=v2/examples/guides/testconfig/main_test.go region=errors -->
```go
func TestMissingRequired(t *testing.T) {
	_, err := configure(env(nil), files(nil)).Load()
	var req *configulator.RequiredError
	if !errors.As(err, &req) {
		t.Fatalf("err = %v, want a RequiredError", err)
	}
	if req.Path != "db.url" {
		t.Errorf("Path = %q, want db.url", req.Path)
	}
}

func TestBadPort(t *testing.T) {
	getenv := env(map[string]string{"MYAPP_HTTP_PORT": "http", "MYAPP_DB_URL": "x"})
	_, err := configure(getenv, files(nil)).Load()
	var pe *configulator.ParseError
	if !errors.As(err, &pe) {
		t.Fatalf("err = %v, want a ParseError", err)
	}
	if pe.Path != "http.port" || pe.Source != "MYAPP_HTTP_PORT" {
		t.Errorf("got path %q source %q", pe.Path, pe.Source)
	}
}
```
<!-- /docgen:code -->

The full list of types is in [Errors](../reference/go/errors.md).

### Run the tests

The verbose output has a timing on every line. Cutting it with `sed` leaves output that is the same on every run:

<!-- docgen:output exec="scripts/docs-run.sh -g '^(---|PASS)' -e 's/ [(].*//' v2/examples/guides/testconfig go test -count=1 -v ." -->
```text
--- PASS: TestDefaults
--- PASS: TestEnvOverridesFile
--- PASS: TestRunPrintsRedactedConfig
--- PASS: TestMissingRequired
--- PASS: TestBadPort
--- PASS: TestExplicitFileMissing
--- PASS: TestReaderErrorIsNotAbsence
--- PASS: TestDefaultSkipsRequired
PASS
```
<!-- /docgen:output -->

### Go pitfalls

Tests that call `t.Setenv` cannot run with `t.Parallel`, which is the main reason to prefer `WithEnviron`.

In Go, a map from path to content stands in for the file system through the file reader, and a path that is not in the map must look like a missing file. The loader skips a search path only when the reader reports that the file does not exist. Any other error from the reader fails the load, so a fake that returns a made-up error for a missing file breaks the test. A reader error that is not `os.IsNotExist` is a `SearchPathError`:

<!-- docgen:output exec="scripts/docs-run.sh -g '^ +main_test' -e 's/^ +main_test.go:[0-9]+: //' v2/examples/guides/testconfig go test -count=1 -v -run Reader ." -->
```text
config search path config.yaml: permission denied
```
<!-- /docgen:output -->

`Default()` applies defaults only, so a required field with no default stays empty and reports no error:

<!-- docgen:output exec="scripts/docs-run.sh -g '^ +main_test' -e 's/^ +main_test.go:[0-9]+: //' v2/examples/guides/testconfig go test -count=1 -v -run DefaultSkips ." -->
```text
Default returned no error and db.url = ""
```
<!-- /docgen:output -->

Use `Load` when a test needs required fields and `Validate` to run. A path named explicitly must be readable. A path in `FileOptions.Explicit` that the reader reports as `fs.ErrNotExist` gives a `MissingFileError`.

### Related pages

- [Layers and precedence](../concepts/layers.md)
- [Load a config file](load-a-config-file.md)
- [Errors](../reference/go/errors.md)
- [Package configulator](../reference/go/configulator.md)
- [Migrate from another config loader](migrate.md)

<!-- docgen:include repo=rust file=docs/guides/test-config-loading.md section=Rust level=2 -->
## Rust

The loader reads the real environment and the real process arguments unless a test replaces them. The `testing` feature adds `with_env_vars` and `with_cli_args` for that. There is no injection point for the file layer: a test writes a real file into a temporary directory with the `tempfile` crate and points `paths` at it. The tests on this page run in parallel and leave nothing behind.

### 1. Turn on the `testing` feature

Add the feature as a dev-dependency, next to the normal one, and add `tempfile`:

```sh
cargo add --dev configulator-rs --features testing
cargo add --dev tempfile
```

### 2. Put the loader in one function

The tests call the same function as `main`, so no test can leave a layer out. It takes the search paths, because a test has its own directory:

```rust
/// The loader of the app. Tests call it with their own file paths.
pub fn configure(paths: Vec<std::path::PathBuf>) -> Configulator<TestedConfig> {
    Configulator::<TestedConfig>::new()
        .with_file(FileOptions {
            paths,
            ..FileOptions::new(serde_loader(|s| serde_yaml_ng::from_str(s)))
        })
        .with_environment_variables(EnvironmentVariableOptions {
            prefix: "MYAPP_".into(),
            separator: "_".into(),
        })
        .with_cli_flags(CLIFlagOptions {
            separator: ".".into(),
        })
}
```

The config has a log level, a listener and a required, secret database URL, with a `Validate` impl that checks the log level:

```rust
#[derive(Config, Debug)]
pub struct TestedConfig {
    #[configulator(name = "log-level", default = "info", description = "log level")]
    pub log_level: String,

    #[configulator(name = "http", nested)]
    pub http: Listener,

    #[configulator(name = "db", nested)]
    pub db: Store,
}
```

```rust
#[derive(Config, Debug)]
pub struct Listener {
    #[configulator(name = "host", default = "localhost", description = "listen address")]
    pub host: String,

    #[configulator(
        name = "port",
        short = 'p',
        default = "8080",
        description = "listen port"
    )]
    pub port: u16,
}
```

```rust
#[derive(Config, Debug)]
pub struct Store {
    #[configulator(name = "url", required, secret, description = "database URL")]
    pub url: String,
}
```

### 3. Test the defaults

`Configulator::defaults()` returns the config with only the defaults applied. It reads no file, no variable and no argument, and it skips the `required` check and `Validate`, so `db.url` stays empty:

```rust
#[test]
fn defaults() {
    let config = configure(vec![]).defaults().unwrap();
    assert_eq!(config.log_level, "info");
    assert_eq!(config.http.port, 8080);
    assert_eq!(config.db.url, "");
}
```

### 4. Test the layers

Write a file, then inject the environment and the arguments. The environment wins over the file for `http.port`, and the file supplies `log-level`. Always call `with_cli_args`, even with `vec![]`:

```rust
#[test]
fn env_overrides_file() {
    let dir = tempfile::tempdir().unwrap();
    let path = dir.path().join("config.yaml");
    std::fs::write(&path, "log-level: debug\nhttp:\n  port: 9090\n").unwrap();

    let config = configure(vec![path])
        .with_env_vars(vars(&[
            ("MYAPP_HTTP_PORT", "9001"),
            ("MYAPP_DB_URL", "postgres://bob@db.example.com/app"),
        ]))
        .with_cli_args(vec![])
        .load()
        .unwrap();

    assert_eq!(config.log_level, "debug");
    assert_eq!(config.http.port, 9001);
}
```

A flag wins over the environment:

```rust
#[test]
fn flag_overrides_env() {
    let config = configure(vec![])
        .with_env_vars(vars(&[("MYAPP_HTTP_PORT", "9001"), ("MYAPP_DB_URL", "x")]))
        .with_cli_args(args(&["-p", "7000"]))
        .load()
        .unwrap();
    assert_eq!(config.http.port, 7000);
}
```

### 5. Test where a value came from

`load_with_report` returns the `Report`. `origin(path)` gives the layer and a detail: the variable name, the flag, the file path or `default tag`. `report.file()` is the file that was loaded:

```rust
#[test]
fn report_names_the_origin_of_each_value() {
    let dir = tempfile::tempdir().unwrap();
    let path = dir.path().join("config.yaml");
    std::fs::write(&path, "log-level: warn\n").unwrap();

    let (_, report) = configure(vec![path.clone()])
        .with_env_vars(vars(&[("MYAPP_DB_URL", "x"), ("MYAPP_HTTP_PORT", "9001")]))
        .with_cli_args(args(&["--http.host", "example.com"]))
        .load_with_report()
        .unwrap();

    assert_eq!(report.origin("http.port").unwrap().layer, Layer::Env);
    assert_eq!(
        report.origin("http.port").unwrap().detail,
        "MYAPP_HTTP_PORT"
    );
    assert_eq!(report.origin("http.host").unwrap().layer, Layer::Cli);
    assert_eq!(report.origin("log-level").unwrap().layer, Layer::File);
    assert_eq!(report.origin("db.url").unwrap().layer, Layer::Env);
    assert_eq!(report.file(), Some(path.to_str().unwrap()));
}
```

### 6. Test the errors

Match the variant, then read its fields. Do not compare message text. For a validation error the cause is inside the variant:

```rust
#[test]
fn required_is_a_typed_error() {
    let err = configure(vec![])
        .with_env_vars(vars(&[]))
        .with_cli_args(vec![])
        .load()
        .unwrap_err();
    assert!(matches!(err, ConfigulatorError::Required { ref path } if path == "db.url"));
}

#[test]
fn bad_port_is_a_parse_error() {
    let err = configure(vec![])
        .with_env_vars(vars(&[("MYAPP_HTTP_PORT", "http"), ("MYAPP_DB_URL", "x")]))
        .with_cli_args(vec![])
        .load()
        .unwrap_err();
    match err {
        ConfigulatorError::ParseError {
            path,
            source,
            value,
            ..
        } => {
            assert_eq!(path, "http.port");
            assert_eq!(source, "MYAPP_HTTP_PORT");
            assert_eq!(value, "http");
        }
        other => panic!("want a ParseError, got {other}"),
    }
}

#[test]
fn validation_error_holds_the_cause() {
    let err = configure(vec![])
        .with_env_vars(vars(&[("MYAPP_LOG_LEVEL", "loud"), ("MYAPP_DB_URL", "x")]))
        .with_cli_args(vec![])
        .load()
        .unwrap_err();
    assert!(matches!(err, ConfigulatorError::ValidationError(_)));
    assert_eq!(
        err.to_string(),
        "validation error: invalid log level \"loud\""
    );
}
```

A file named explicitly must exist:

```rust
#[test]
fn explicit_file_must_exist() {
    let dir = tempfile::tempdir().unwrap();
    let missing = dir.path().join("absent.yaml");
    let err = configure(vec![])
        .with_file(configulator::FileOptions {
            explicit: Some(missing),
            ..configulator::FileOptions::new(configulator::serde_loader(|s| {
                serde_yaml_ng::from_str(s)
            }))
        })
        .with_env_vars(vars(&[("MYAPP_DB_URL", "x")]))
        .with_cli_args(vec![])
        .load()
        .unwrap_err();
    assert!(matches!(err, ConfigulatorError::ExplicitFileError { .. }));
}
```

### 7. Run the tests

```text
test bad_port_is_a_parse_error ... ok
test defaults ... ok
test defaults_skip_the_required_check ... ok
test env_overrides_file ... ok
test explicit_file_must_exist ... ok
test flag_overrides_env ... ok
test report_names_the_origin_of_each_value ... ok
test required_is_a_typed_error ... ok
test validation_error_holds_the_cause ... ok
```

### Pitfalls

**Leaving out `with_cli_args`.** With `with_cli_flags` on and no `with_cli_args`, the loader parses the arguments of the process. Under `cargo test` those are the harness's own, such as `--nocapture` or a test name filter. The loader treats them as flags and returns a `CLIError`, so a test passes on one machine and fails with `cargo test -- --nocapture` on another. The same call from a program run with `--nocapture`:

```rust
fn main() {
    let env = HashMap::from([("MYAPP_DB_URL".to_string(), "x".to_string())]);
    match configure(vec![]).with_env_vars(env).load() {
        Ok(config) => println!("loaded {config:?}"),
        Err(e) => println!("{e}"),
    }
}
```

```text
error: unexpected argument '--nocapture' found

Usage: troubleshoot-args [OPTIONS]

For more information, try '--help'.
```

**Leaving out `with_env_vars`.** The loader reads the real environment, so a test depends on the machine. Pass a map, even an empty one.

**Expecting `defaults()` to check anything.** It skips `required` and `Validate`. Use `load()` when a test needs them.

**Setting the process environment.** `std::env::set_var` changes the environment for every test thread, and is `unsafe` in the 2024 edition. Use `with_env_vars`.

### Related

- [Handle load errors](https://github.com/USA-RedDragon/configulator-rs/blob/16bfa9d0a2185e20563a9b0562b45a9500d67bb4/docs/guides/load-errors.md) lists the error variants.
- [Builder methods](../reference/rust/builder.md)
- [Migrate from clap, figment or envy](https://github.com/USA-RedDragon/configulator-rs/blob/16bfa9d0a2185e20563a9b0562b45a9500d67bb4/docs/guides/migrate.md)
<!-- /docgen:include -->
