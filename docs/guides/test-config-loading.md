# Test code that loads config

Tests for config loading need no real files and no changes to the process environment. The loader takes its environment lookup and its file reader as inputs, so a test passes in a map and a few strings and checks the result. This guide covers what to inject, what to assert and the mistakes that make a config test depend on the machine it runs on.

## What to inject

The loader touches the machine in two places: it reads environment variables and it reads config files. Replace both with values the test owns. A map stands in for the environment, and a map from path to content stands in for the file system. A path that is not in the map must look like a missing file to the loader, so the test can also cover the case where no file exists.

Everything else in the loader is plain code on the generated schema, so a test of the loader is an ordinary unit test. It can run in parallel with other tests and leaves nothing behind. Changing the real process environment from a test is the main thing to avoid, because it makes tests depend on each other and on the machine.

## Test the defaults

The defaults layer needs no file and no environment. Ask the config struct for its defaults and compare them with what the struct tags declare. This test needs no fakes at all. It checks defaults only, so a required field with no default stays empty and reports no error.

## Test the layers

To check precedence, give the test a file and an environment that both set the same key, and set a different key only in the file. The environment value must win for the shared key, and the file value must appear for the other. The layers are the same ones that run in production, in the same order, as described in [Layers and precedence](../concepts/layers.md), so the test exercises the real rules and not a copy of them.

## Assert typed errors

A failed load returns a typed error. Match the type, then check its fields, which say which key and which input failed. Do not compare message text, which can change between releases. The error types and their fields are defined in [the specification](../concepts/spec.md).

## Pitfalls

- **A reader error that is not "not found" is an error.** The loader skips a search path only when the reader reports that the file does not exist. Any other error from the reader fails the load, so a fake that returns a made-up error for a missing file breaks the test.
- **Defaults do not check required fields.** Use a full load when a test needs required fields and validation to run.
- **Leaving out the environment injection reads the real environment.** A test that omits it passes on a machine with no `MYAPP_` variables and fails on a developer machine that has some. Build the loader in one helper so the injection cannot be left out.
- **An explicit file is not searched for.** A path named explicitly must be readable, and a reader that reports it missing gives a missing-file error, not a skipped file.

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

A reader error that is not `os.IsNotExist` is a `SearchPathError`:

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

Use `Load` when a test needs required fields and `Validate` to run. A path in `FileOptions.Explicit` that the reader reports as `fs.ErrNotExist` gives a `MissingFileError`.

### Related pages

- [Layers and precedence](../concepts/layers.md)
- [Load a config file](load-a-config-file.md)
- [Errors](../reference/go/errors.md)
- [Package configulator](../reference/go/configulator.md)
- [Migrate from viper or hand-rolled flags](migrate.md)
