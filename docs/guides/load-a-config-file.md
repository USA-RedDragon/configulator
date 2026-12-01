# Load a config file

Read settings from a config file that sits next to the program, let the operator pick another file with `--config`, and know what happens when the file is missing or empty. The file layer sits between the defaults and the environment, so a value in the file replaces a default and an environment variable or a flag replaces the file.

## Where the file layer sits

The layers apply in this order, and a later layer replaces an earlier one:

1. Defaults
2. The config file
3. Environment variables
4. Command-line flags

The flag parser reads the command line before the file layer runs, because the command line can supply `--config`. The flag values are still merged last. Nested structs merge field by field, so a file that sets `http.port` leaves the other `http` fields at their defaults. A list in the file replaces the whole list from a lower layer and never adds to it. See [Layers and precedence](../concepts/layers.md).

A key in the file with a `null` value counts as absent. A key that is present with a zero value, such as `0` or an empty string, replaces the default.

## Search paths and an explicit file

The program lists search paths for files that may or may not be there, such as a local config and one in a system directory. The first path that can be read wins, and the paths after it are not read.

`--config` names one file, and `-c` is its shorthand. The flag's help shows the first search path as its default, and using that default is not an explicit request. An explicit file must exist and be readable. Naming a file that does not exist is an error that names the path, and the search paths are not tried instead. This is deliberate: a program that quietly used another file could run with settings the operator did not choose.

If the program does not turn on the file layer, no `--config` flag exists, and passing one is an unknown-flag error.

## No file found and empty files

When no search path exists, the file layer adds nothing, and the program runs on defaults, environment variables and flags. The origin report has no file entry in that case, because no file was read. A program can require that a file be found, which turns this case into an error.

An empty file is a file that was found and has no keys. It loads as zero keys, which is different from no file found. The origin report names the file, and every value is a default.

A search path that exists but cannot be read, such as a directory, is an error. Only a path that does not exist is skipped.

## Pitfalls

**A file extension the program cannot read.** Whether the format is chosen by extension depends on the language. Set the program up to read each format a user might pass to `--config`. See [Use JSON, YAML or TOML files](file-formats.md).

**A misspelled key.** Whether an unknown key is an error depends on the language and, in Go, on the decoder. Where it is ignored, the program loads without an error and keeps the default. Where it is rejected, the misspelling is an error that names the full dotted path of the key.

**A directory in the search path.** It is an error, not a soft miss.

## Go

### Declare the config

The config is a plain struct. Each field has a `name` tag, which is its key in the file, and a `default` for when nothing sets it:

<!-- docgen:code file=v2/examples/guides/fileyaml/main.go symbol=Config -->
```go
type Config struct {
	LogLevel string        `name:"log-level" default:"info" description:"log level"`
	Timeout  time.Duration `name:"timeout" default:"30s" description:"request timeout"`
	HTTP     HTTP          `name:"http"`
}
```
<!-- /docgen:code -->

<!-- docgen:code file=v2/examples/guides/fileyaml/main.go symbol=HTTP -->
```go
type HTTP struct {
	Host string `name:"host" default:"localhost" description:"listen address"`
	Port uint16 `name:"port" default:"8080" description:"listen port"`
}
```
<!-- /docgen:code -->

Run `go generate` once. The `go:generate` line in the program writes `config_configulator.go`, which has `ConfigSchema` and `ConfigPFlagHooks`.

### Turn on the file layer

`WithFile` enables the file layer. `Search` lists the paths to try, and `Decoders` maps a file extension to the function that decodes it. YAML needs a decoder library, and the keys are literal extensions, so the program registers both `.yaml` and `.yml`:

<!-- docgen:code file=v2/examples/guides/fileyaml/main.go region=run -->
```go
func run(args []string, getenv configulator.Getenv, out io.Writer) error {
	fs := pflag.NewFlagSet("fileyaml", pflag.ContinueOnError)
	c := configulator.New(ConfigSchema()).
		WithEnviron(getenv).
		WithFile(&configulator.FileOptions{
			Search:   []string{"config.yaml", "/etc/myapp/config.yaml"},
			Decoders: configulator.Decoders{".yaml": yaml.Unmarshal, ".yml": yaml.Unmarshal},
		}).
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
	if file := c.Report().File(); file.Path != "" {
		fmt.Fprintf(out, "file: %s\n", file.Path)
	}
	return nil
}
```
<!-- /docgen:code -->

`cpflag.Bind` adds the config flags and a `--config` flag to the flag set. It runs after `WithFile`, so `--config` shows the first search path as its default.

### The file in the search path

The program finds `config.yaml` in its working directory:

<!-- docgen:code file=v2/examples/guides/fileyaml/config.yaml -->
```yaml
log-level: debug
http:
  port: 9090
```
<!-- /docgen:code -->

<!-- docgen:output exec="cd v2/examples/guides/fileyaml && go run ." -->
```text
log-level = debug
timeout = 30s
http.host = localhost
http.port = 9090
file: config.yaml
```
<!-- /docgen:output -->

The file sets `log-level` and `http.port`. Every other field keeps its default. The last line comes from the origin report and names the file that was read.

An environment variable or a flag replaces the file value. The names of the variables are covered in [Read environment variables](environment-variables.md):

<!-- docgen:output exec="cd v2/examples/guides/fileyaml && MYAPP_HTTP_PORT=9001 go run . --log-level=warn" -->
```text
log-level = warn
timeout = 30s
http.host = localhost
http.port = 9001
file: config.yaml
```
<!-- /docgen:output -->

### A different file with `--config`

Leaving `--config` out keeps the search path:

<!-- docgen:output exec="cd v2/examples/guides/fileyaml && go run . --help" exit=0 -->
```text
Usage of fileyaml:
  -c, --config string      config file (default "config.yaml")
      --http.host string   listen address (default "localhost")
      --http.port uint16   listen port (default 8080)
      --log-level string   log level (default "info")
      --timeout duration   request timeout (default 30s)
```
<!-- /docgen:output -->

Naming a file that does not exist is an error:

<!-- docgen:output exec="cd v2/examples/guides/fileyaml && go run . --config nope.yaml" exit=1 -->
```text
error: config file nope.yaml: stat nope.yaml: no such file or directory
exit status 1
```
<!-- /docgen:output -->

### No file found

Running the program from the parent directory, which has no `config.yaml`, shows the defaults-only run:

<!-- docgen:output exec="cd v2/examples/guides && go run ./fileyaml" -->
```text
log-level = info
timeout = 30s
http.host = localhost
http.port = 8080
```
<!-- /docgen:output -->

There is no `file:` line, because no file was read. Set `RequireFound: true` in `FileOptions` to make this case a `NoFileFoundError`.

### An empty file

<!-- docgen:output exec="cd v2/examples/guides/fileyaml && go run . --config empty.yaml" -->
```text
log-level = info
timeout = 30s
http.host = localhost
http.port = 8080
file: empty.yaml
```
<!-- /docgen:output -->

The `file:` line names `empty.yaml`, and every value is a default.

### Go pitfalls

**A file extension with no decoder.** A path with no extension is an error that names the path. Only the extensions in `Decoders` load. The decoder is picked from the lower-case extension, and the map keys are matched literally, so `.yml` and `.yaml` are two entries. A `.txt` file is an error even when its content is valid YAML:

<!-- docgen:output exec="cd v2/examples/guides/fileyaml && go run . --config notes.txt" exit=1 -->
```text
error: no decoder configured for ".txt" (file notes.txt)
exit status 1
```
<!-- /docgen:output -->

**A misspelled key.** The YAML decoder in this program ignores keys that match no field. `typo.yaml` has `log-levle` in place of `log-level`, and the program loads it without an error and keeps the default:

<!-- docgen:output exec="cd v2/examples/guides/fileyaml && go run . --config typo.yaml" -->
```text
log-level = info
timeout = 30s
http.host = localhost
http.port = 9090
file: typo.yaml
```
<!-- /docgen:output -->

The built-in JSON decoder rejects unknown keys, as shown in [Use JSON, YAML or TOML files](file-formats.md).

**A directory in the search path.** If `config.yaml` is a directory, `Load` returns a `SearchPathError`, and does not skip it as it would a missing path.

### Go reference

- [Struct tags](../reference/go/struct-tags.md) for `name` and `default`.
- [Errors](../reference/go/errors.md) for `MissingFileError`, `SearchPathError` and `NoFileFoundError`.
- [Package configulator](../reference/go/configulator.md) for `WithFile` and `FileOptions`.
- [Names of keys, variables and flags](../concepts/naming.md) for how a `name` tag becomes a key.
- [Use JSON, YAML or TOML files](file-formats.md) for the other formats.
