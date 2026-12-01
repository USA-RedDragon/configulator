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
