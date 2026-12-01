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
- Maps and lists of structs are skipped by the environment layer. Set them in a file. Opting a collection into the environment by name is an error when the code is generated.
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

<!-- docgen:output exec="cd v2/examples/guides/envvars && go run . -prefix myapp_" exit=1 -->
```text
error: EnvironmentVariableOptions.Prefix "myapp_": must be uppercase; env names are constructed uppercase and a lowercase prefix can never match
exit status 1
```
<!-- /docgen:output -->

**A separator with a hyphen:**

<!-- docgen:output exec="cd v2/examples/guides/envvars && go run . -separator a-b" exit=1 -->
```text
error: EnvironmentVariableOptions.Separator "a-b": must not contain "-"; tag-segment folding would desync the constructed name from the lookup name
exit status 1
```
<!-- /docgen:output -->

**A value that does not parse.** The error names the field and the variable:

<!-- docgen:output exec="cd v2/examples/guides/envvars && env MYAPP_HTTP_LISTEN_PORT=abc go run ." exit=1 -->
```text
error: http.listen-port: cannot parse "abc" from MYAPP_HTTP_LISTEN_PORT: strconv.ParseUint: parsing "abc": invalid syntax
exit status 1
```
<!-- /docgen:output -->

**An empty number:**

<!-- docgen:output exec="cd v2/examples/guides/envvars && env MYAPP_HTTP_LISTEN_PORT= go run ." exit=1 -->
```text
error: http.listen-port: cannot parse "" from MYAPP_HTTP_LISTEN_PORT: strconv.ParseUint: parsing "": invalid syntax
exit status 1
```
<!-- /docgen:output -->

### Go reference

- [Struct tags](../reference/go/struct-tags.md) for `env`.
- [Errors](../reference/go/errors.md) for `BadEnvOptionsError` and `ParseError`.
- [Package configulator](../reference/go/configulator.md) for `EnvironmentVariableOptions`.
- [Markdown table](../reference/go/markdown-table.md) for the generated variable table.
- [Layers and precedence](../concepts/layers.md) for what replaces what.
- [Load a config file](load-a-config-file.md) for the layer below this one.

<!-- docgen:include repo=rust file=docs/guides/environment-variables.md section=Rust level=2 -->
## Rust

### Declare the config

The config has a nested struct, a list, a bool, a nested struct with an `env` rename, and a field with `env = "-"`:

```rust
#[derive(Config, Debug)]
pub struct EnvApp {
    #[configulator(
        name = "log-level",
        default = "info",
        description = "log level: debug, info, warn or error"
    )]
    pub log_level: String,

    #[configulator(name = "debug", description = "print debug output")]
    pub debug: bool,

    #[configulator(name = "tags", description = "labels added to every record")]
    pub tags: Vec<String>,

    #[configulator(name = "http", nested)]
    pub http: EnvHttp,

    #[configulator(name = "cache", env = "CACHE_SERVER", nested)]
    pub cache: EnvCache,

    #[configulator(
        name = "scratch-dir",
        env = "-",
        default = "/var/tmp/myapp",
        description = "scratch directory, never read from the environment"
    )]
    pub scratch_dir: String,
}
```

```rust
#[derive(Config, Debug)]
pub struct EnvHttp {
    #[configulator(
        name = "host",
        default = "localhost",
        description = "address to listen on"
    )]
    pub host: String,

    #[configulator(
        name = "listen-port",
        default = "8080",
        description = "port to listen on"
    )]
    pub port: u16,
}
```

```rust
#[derive(Config, Debug)]
pub struct EnvCache {
    #[configulator(
        name = "addr",
        default = "cache.example.com:6379",
        description = "cache address"
    )]
    pub addr: String,
}
```

### Turn on the environment layer

`with_environment_variables` takes an `EnvironmentVariableOptions` with the prefix and the separator. The prefix is used as written, so it includes its trailing `_`. A real program writes both as constants. The program here reads them from its arguments, so the examples below can change them, and it reads variables from a map with `with_env_vars`, so no output depends on the machine. `with_env_vars` needs the `testing` feature. A real program leaves it out and the load reads the process environment.

```rust
let result = Configulator::<EnvApp>::new()
    .with_environment_variables(EnvironmentVariableOptions { prefix, separator })
    .with_env_vars(vars)
    .load_without_validation();
```

With no variables set, every field has its default:

```text
log-level = info
debug = false
tags = []
http.host = localhost
http.listen-port = 8080
cache.addr = cache.example.com:6379
scratch-dir = /var/tmp/myapp
```

### Set variables

```text
log-level = debug
debug = true
tags = [web eu blue]
http.host = localhost
http.listen-port = 9001
cache.addr = cache.example.com:6379
scratch-dir = /var/tmp/myapp
```

A list is comma separated, and the elements are not trimmed. Use `with_array_separator` to change the separator. It applies to the environment and to list defaults.

### Rename one level with `env`

`env = "CACHE_SERVER"` on the `cache` field replaces `CACHE` in the names of its fields. The flag and the file key keep the name `cache`:

```text
log-level = info
debug = false
tags = []
http.host = localhost
http.listen-port = 8080
cache.addr = cache.example.org:6379
scratch-dir = /var/tmp/myapp
```

### Keep a field out with `env = "-"`

`scratch-dir` has `env = "-"`. Setting `MYAPP_SCRATCH_DIR` does nothing:

```text
log-level = info
debug = false
tags = []
http.host = localhost
http.listen-port = 8080
cache.addr = cache.example.com:6379
scratch-dir = /var/tmp/myapp
```

### An empty prefix or another separator

An empty prefix gives names such as `LOG_LEVEL`:

```text
log-level = info
debug = false
tags = []
http.host = localhost
http.listen-port = 8080
cache.addr = cache.example.com:6379
scratch-dir = /var/tmp/myapp
```

With the separator `__`, the nested name is `MYAPP_HTTP__LISTEN_PORT`, and the single-underscore name no longer matches:

```text
log-level = info
debug = false
tags = []
http.host = localhost
http.listen-port = 9001
cache.addr = cache.example.com:6379
scratch-dir = /var/tmp/myapp
```

An empty separator means `_`. Set it anyway, so a later change of the default cannot rename your variables.

### Values

An empty variable is a value. For a string it is the empty string, for a list it is the empty list, and for a number it is a parse error:

```text
log-level = 
debug = false
tags = []
http.host = localhost
http.listen-port = 8080
cache.addr = cache.example.com:6379
scratch-dir = /var/tmp/myapp
```

A bool reads `1`, `t`, `T`, `TRUE`, `true`, `True`, `0`, `f`, `F`, `FALSE`, `false` and `False`. Anything else is a parse error. `T` is true:

```text
log-level = info
debug = true
tags = []
http.host = localhost
http.listen-port = 8080
cache.addr = cache.example.com:6379
scratch-dir = /var/tmp/myapp
```

Maps and lists of structs get no variables. Set them in a file. An `env = "NAME"` on one is a compile error. See [Derive attributes](../reference/rust/attributes.md).

### Tests

Tests give variables to the load with `with_env_vars`, so the process environment stays untouched. It needs the `testing` feature of `configulator-rs` as a dev dependency. See [Builder methods](../reference/rust/builder.md).

### Pitfalls

**A lowercase prefix.** The load returns `BadEnvOptions`. Names are built in upper case, so a lowercase prefix can never match:

```text
error: EnvironmentVariableOptions.Prefix "myapp_": must be uppercase; env names are constructed uppercase and a lowercase prefix can never match
```

**A separator with a hyphen:**

```text
error: EnvironmentVariableOptions.Separator "a-b": must not contain "-"; tag-segment folding would desync the constructed name from the lookup name
```

**A value that does not parse.** The error names the key and the variable:

```text
error: http.listen-port: cannot parse "abc" from MYAPP_HTTP_LISTEN_PORT: invalid digit found in string
```

**An empty number:**

```text
error: http.listen-port: cannot parse "" from MYAPP_HTTP_LISTEN_PORT: cannot parse integer from empty string
```

**A bad bool:**

```text
error: debug: cannot parse "yes" from MYAPP_DEBUG: invalid boolean
```

**A path for the config file.** There is no built-in variable for it. Read your own and pass it as `FileOptions::explicit`, as in [Load a config file](https://github.com/USA-RedDragon/configulator-rs/blob/16bfa9d0a2185e20563a9b0562b45a9500d67bb4/docs/guides/load-a-config-file.md).

### Related

- [Derive attributes](../reference/rust/attributes.md) for `env`.
- [Errors](../reference/rust/errors.md) for `BadEnvOptions` and `ParseError`.
- [Builder methods](../reference/rust/builder.md) for `EnvironmentVariableOptions`.
- [Layers and precedence](https://github.com/USA-RedDragon/configulator-rs/blob/16bfa9d0a2185e20563a9b0562b45a9500d67bb4/docs/concepts/layers.md) for what replaces what.
- [Load a config file](https://github.com/USA-RedDragon/configulator-rs/blob/16bfa9d0a2185e20563a9b0562b45a9500d67bb4/docs/guides/load-a-config-file.md) for the layer below this one.
<!-- /docgen:include -->
