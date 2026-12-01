# Read environment variables

Let environment variables set config fields, with a prefix that keeps them apart from other programs, names built from the field names, and lists written as comma separated text. Environment variables replace the file and the defaults, and flags replace them.

## How a name is built

A variable name is the prefix, then the name of each level in upper case, joined by the separator. A hyphen in a field name becomes `_`, so `http.listen-port` is `MYAPP_HTTP_LISTEN_PORT`.

- The prefix and the separator are used exactly as written. The hyphen rule applies only to the parts that come from field names.
- An empty prefix gives names such as `LOG_LEVEL`.
- An empty separator means `_`. Another separator such as `__` gives `MYAPP_HTTP__LISTEN_PORT`, and the single-underscore name no longer matches.
- Each level uses the name the field has in the file and on the command line, unless the field renames that level for the environment. Renaming `cache` to `CACHE_SERVER` makes `cache.addr` read `MYAPP_CACHE_SERVER_ADDR`, while the flag and the file key keep their names.
- A field can opt out of the environment. Setting its variable then does nothing.

The names are built once from the field declarations, so the name in a [generated table](../concepts/generator.md) is the name the program reads. See [Names of keys, variables and flags](../concepts/naming.md) for the full rules.

## Values

- A set variable counts as present, even when it is empty. For a string it gives the empty string, and for a list it gives an empty list. For a number it is a parse error, and it does not fall back to the default.
- A list is comma separated. The elements are not trimmed, and empty elements are kept, so `" a ,,b"` is `[" a ", "", "b"]`. The list separator is configurable for the environment and for list defaults. Separator escaping is not supported.
- A bool is read as `1`, `t`, `T`, `TRUE`, `true`, `True`, `0`, `f`, `F`, `FALSE`, `false` or `False`. Anything else is a parse error.
- A duration is written as `45s`, `1h30m` and so on.
- A value that does not parse is an error that names the field and the variable. For a secret field the value is shown as `(redacted)`.
- Maps and lists of structs are skipped by the environment layer, and the generator warns about them. Set them in a file. Opting a collection into the environment by name is an error when the code is generated.
- A variable for a field inside an optional struct sets the field, and the struct is created on the first write.

## Pitfalls

**A lower-case prefix.** A name can never match it, so loading fails with an error about the prefix and does not silently ignore the variables.

**A separator with a hyphen.** A hyphen in a field name is turned into `_` before the name is looked up, so a separator that contains one would give names that never match. Loading fails with an error.

**An empty number.** `MYAPP_HTTP_LISTEN_PORT=` is set to the empty string, so it is a parse error.

**Maps and lists of structs.** They cannot be set from the environment.

## Go

### Declare the config

The config has a nested struct, a list, a bool, and two fields with an `env` tag:

<!-- docgen:code file=v2/examples/guides/envvars/main.go symbol=Config -->
```go
type Config struct {
	LogLevel string   `name:"log-level" default:"info" description:"log level"`
	Debug    bool     `name:"debug" description:"enable debug output"`
	Tags     []string `name:"tags" description:"labels added to every record"`
	HTTP     HTTP     `name:"http"`
	Cache    Cache    `name:"cache" env:"CACHE_SERVER"`
	Scratch  string   `name:"scratch-dir" env:"-" default:"/tmp/myapp" description:"scratch directory, never read from the environment"`
}
```
<!-- /docgen:code -->

<!-- docgen:code file=v2/examples/guides/envvars/main.go symbol=HTTP -->
```go
type HTTP struct {
	Host string `name:"host" default:"localhost" description:"listen address"`
	Port uint16 `name:"listen-port" default:"8080" description:"listen port"`
}
```
<!-- /docgen:code -->

<!-- docgen:code file=v2/examples/guides/envvars/main.go symbol=Cache -->
```go
type Cache struct {
	Addr string `name:"addr" default:"cache.example.com:6379" description:"cache address"`
}
```
<!-- /docgen:code -->

### Turn on the environment layer

`WithEnvironmentVariables` enables the layer. The program reads the prefix and the separator from `-prefix` and `-separator` so the examples below can vary them, and a real program writes them as constants:

<!-- docgen:code file=v2/examples/guides/envvars/main.go region=run -->
```go
func run(args []string, getenv configulator.Getenv, out io.Writer) error {
	fs := flag.NewFlagSet("envvars", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	prefix := fs.String("prefix", "MYAPP_", "environment variable prefix")
	separator := fs.String("separator", "_", "environment variable separator")
	if err := fs.Parse(args); err != nil {
		return err
	}

	cfg, err := configulator.New(ConfigSchema()).
		WithEnviron(getenv).
		WithEnvironmentVariables(&configulator.EnvironmentVariableOptions{
			Prefix:    *prefix,
			Separator: *separator,
		}).
		Load()
	if err != nil {
		return err
	}
	_, err = fmt.Fprint(out, cfg.PrintConfig())
	return err
}
```
<!-- /docgen:code -->

With no variables set, every field has its default:

<!-- docgen:output exec="cd v2/examples/guides/envvars && go run ." -->
```text
log-level = info
debug = false
tags = []
http.host = localhost
http.listen-port = 8080
cache.addr = cache.example.com:6379
scratch-dir = /tmp/myapp
```
<!-- /docgen:output -->

### Set variables

<!-- docgen:output exec="cd v2/examples/guides/envvars && MYAPP_LOG_LEVEL=debug MYAPP_HTTP_LISTEN_PORT=9001 MYAPP_TAGS=web,eu,blue MYAPP_DEBUG=true go run ." -->
```text
log-level = debug
debug = true
tags = [web eu blue]
http.host = localhost
http.listen-port = 9001
cache.addr = cache.example.com:6379
scratch-dir = /tmp/myapp
```
<!-- /docgen:output -->

### Rename one level with `env`

`env:"CACHE_SERVER"` on the `Cache` field replaces `CACHE` in the names of its fields:

<!-- docgen:output exec="scripts/docs-run.sh -g cache v2/examples/guides/envvars env MYAPP_CACHE_SERVER_ADDR=cache.example.org:6379 go run ." -->
```text
cache.addr = cache.example.org:6379
```
<!-- /docgen:output -->

### Keep a field out with `env:"-"`

`scratch-dir` has `env:"-"`. Setting `MYAPP_SCRATCH_DIR` does nothing:

<!-- docgen:output exec="scripts/docs-run.sh -g scratch v2/examples/guides/envvars env MYAPP_SCRATCH_DIR=/elsewhere go run ." -->
```text
scratch-dir = /tmp/myapp
```
<!-- /docgen:output -->

### An empty prefix or another separator

The program passes the prefix from `-prefix ""`:

<!-- docgen:output exec="scripts/docs-run.sh -n 1 v2/examples/guides/envvars env LOG_LEVEL=warn go run . -prefix ''" -->
```text
log-level = warn
```
<!-- /docgen:output -->

With the separator `__`, a nested name is `MYAPP_HTTP__LISTEN_PORT`:

<!-- docgen:output exec="scripts/docs-run.sh -g port v2/examples/guides/envvars env MYAPP_HTTP__LISTEN_PORT=9001 MYAPP_HTTP_LISTEN_PORT=7 go run . -separator __" -->
```text
http.listen-port = 9001
```
<!-- /docgen:output -->

### Options and tests

`WithArraySeparator` changes the list separator for the environment and for list defaults. Tests set variables with `WithEnviron`, which takes the lookup function in place of `os.LookupEnv`. See [Test config loading](test-config-loading.md).

### Go pitfalls

**A lower-case prefix.** `Load` returns a `BadEnvOptionsError`:

<!-- docgen:output exec="scripts/docs-run.sh -x 1 v2/examples/guides/envvars go run . -prefix myapp_" -->
```text
error: EnvironmentVariableOptions.Prefix "myapp_": must be uppercase; env names are constructed uppercase and a lowercase prefix can never match
```
<!-- /docgen:output -->

**A separator with a hyphen:**

<!-- docgen:output exec="scripts/docs-run.sh -x 1 v2/examples/guides/envvars go run . -separator a-b" -->
```text
error: EnvironmentVariableOptions.Separator "a-b": must not contain "-"; tag-segment folding would desync the constructed name from the lookup name
```
<!-- /docgen:output -->

**A value that does not parse.** The error names the field and the variable:

<!-- docgen:output exec="scripts/docs-run.sh -x 1 v2/examples/guides/envvars env MYAPP_HTTP_LISTEN_PORT=abc go run ." -->
```text
error: http.listen-port: cannot parse "abc" from MYAPP_HTTP_LISTEN_PORT: strconv.ParseUint: parsing "abc": invalid syntax
```
<!-- /docgen:output -->

**An empty number:**

<!-- docgen:output exec="scripts/docs-run.sh -x 1 v2/examples/guides/envvars env MYAPP_HTTP_LISTEN_PORT= go run ." -->
```text
error: http.listen-port: cannot parse "" from MYAPP_HTTP_LISTEN_PORT: strconv.ParseUint: parsing "": invalid syntax
```
<!-- /docgen:output -->

### Go reference

- [Struct tags](../reference/go/struct-tags.md) for `env`.
- [Errors](../reference/go/errors.md) for `BadEnvOptionsError` and `ParseError`.
- [Package configulator](../reference/go/configulator.md) for `EnvironmentVariableOptions`.
- [Markdown table](../reference/go/markdown-table.md) for the generated variable table.
- [Layers and precedence](../concepts/layers.md) for what replaces what.
- [Load a config file](load-a-config-file.md) for the layer below this one.
