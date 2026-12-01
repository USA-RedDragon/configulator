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
