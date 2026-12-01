# Use command-line flags

Turn every field of the config struct into a command-line flag, so that a flag replaces the value from the file and the environment, `--config` picks a config file, and `--help` lists the defaults without printing secrets.

## How fields become flags

Each field that can be set from a single value gets one flag. The flag name comes from the field's name, and nested fields join their names with the flag separator, which is usually `.`. A field `port` inside `http` becomes `--http.port`. The names follow the same rules as keys and variables, described in [Names of keys, variables and flags](../concepts/naming.md). A field can set its own flag name and a one-letter shorthand, and a secret field keeps its value out of the help text and out of error messages.

The flags are the top layer. The flag parser reads the command line before the file layer runs, because `--config` names the file, but the flag values are merged last, so a flag replaces the same setting from the file, the environment and the defaults. A flag that was not passed on the command line has no effect, even when its default differs from the value in the file. See [Layers and precedence](../concepts/layers.md).

Collections, meaning maps and lists of structs, get no flags. They can be set in the file only.

## The config file flag

The loader adds `--config` to the flags. It names one config file, and it travels outside the config values, so no field is needed for it. The file must exist. A missing file is an error and the search paths are not tried instead. The default shown in the help is the first search path. See [Load a config file](load-a-config-file.md).

## Bool flags

A bool flag is set with `--debug` or `--debug=true`, and cleared with `--debug=false`. The value has to follow an equals sign. In `--debug false` the flag is set and `false` becomes the next argument, so the program sees it as a positional argument. This holds in both languages.

## Lists on the command line

How a list of scalars is written depends on the flag parser, not on configulator. Some parsers accept a repeated flag and also split one value at commas, and others accept only repeated flags and treat a comma as part of one element. Check the capability table in [Spec](../concepts/spec.md) before you document a list flag for your users.

## Help and secrets

`--help` lists every flag with its default and description. The help leaves out the default of a secret field, so a token set in the struct never prints.

## Pitfalls

**A value that does not parse.** Whether the flag parser or the loader rejects it depends on the language; either way the message names the flag. A bad value from an environment variable is a parse error from the loader instead, and it names the variable. See [Handle load errors](load-errors.md).

**Two flags with the same name or shorthand.** If the flag set already has a flag with the name or shorthand of a config flag, or two config fields produce the same flag, the load fails with a flag conflict error and the program does not panic. See [Handle load errors](load-errors.md).

**Passing a list value in the wrong form.** A comma-separated value and a repeated flag are not the same thing for every parser.

## Related

- [Use subcommands](subcommands.md) binds the flags once for a whole command tree.
- [Handle load errors](load-errors.md) lists every error that the load returns.
- [Names of keys, variables and flags](../concepts/naming.md) covers flag names.
- [Layers and precedence](../concepts/layers.md) describes the order of the layers.

## Go

The Go flag support lives in two packages. `flags/pflag` binds the config to a pflag `FlagSet`, which cobra uses, and `flags/std` binds it to a standard library `flag.FlagSet`. The generator option `-flags` picks which one the generated hooks target. Both are described in [Package flags/pflag](../reference/go/pflag.md) and [Package flags/std](../reference/go/std.md), and the tags are in [Struct tags](../reference/go/struct-tags.md).

### Use with cobra

The command reads the loaded config in `RunE` through the context, so no global variable is needed. Two struct tags matter for cobra. `short` gives a field a one-letter flag, and `secret:"true"` keeps the value out of `--help`, error messages and `PrintConfig`:

<!-- docgen:code file=v2/examples/guides/cobra/main.go symbol=Config -->
```go
type Config struct {
	LogLevel string `name:"log-level" short:"l" default:"info" description:"log level"`
	HTTP     HTTP   `name:"http"`
	Token    string `name:"token" default:"changeme" secret:"true" description:"API token"`
}
```
<!-- /docgen:code -->

<!-- docgen:code file=v2/examples/guides/cobra/main.go symbol=HTTP -->
```go
type HTTP struct {
	Host string `name:"host" default:"localhost" description:"listen address"`
	Port uint16 `name:"port" short:"p" default:"8080" description:"listen port"`
}
```
<!-- /docgen:code -->

The `go:generate` line passes `-flags pflag`. Run `go generate` once and the generator writes `config_configulator.go` with `ConfigSchema` and `ConfigPFlagHooks`.

Bind the flags and store the Configulator in the context:

<!-- docgen:code file=v2/examples/guides/cobra/main.go region=command -->
```go
func newCommand(pitfall string, getenv configulator.Getenv, readFile func(string) ([]byte, error)) *cobra.Command {
	cmd := &cobra.Command{
		Use:           "myapp",
		Short:         "Print the loaded config",
		SilenceUsage:  true,
		SilenceErrors: pitfall != "cobra-errors",
		RunE: func(cmd *cobra.Command, _ []string) error {
			c, err := configulator.FromContext[Config](cmd.Context())
			if err != nil {
				return err
			}
			cfg, err := c.Load()
			if err != nil {
				return err
			}
			_, err = fmt.Fprint(cmd.OutOrStdout(), cfg.PrintConfig())
			return err
		},
	}

	c := configulator.New(ConfigSchema()).
		WithEnvironmentVariables(&configulator.EnvironmentVariableOptions{Prefix: "MYAPP_"}).
		WithFile(&configulator.FileOptions{
			Search:   []string{"config.yaml"},
			Decoders: configulator.Decoders{".yaml": yaml.Unmarshal, ".yml": yaml.Unmarshal},
		}).
		WithEnviron(getenv).
		WithReadFile(readFile)
	cpflag.Bind(c, cmd.Flags(), ConfigPFlagHooks(), nil)

	if pitfall != "no-context" {
		cmd.SetContext(c.WithContext(context.Background()))
	}
	return cmd
}
```
<!-- /docgen:code -->

Three calls connect the config to cobra:

- `cpflag.Bind` adds one flag per field, plus `--config` with the `-c` shorthand, to `cmd.Flags()`. It runs after `WithFile`, so `--config` shows the first search path as its default.
- `c.WithContext` returns a context that holds the Configulator, and `cmd.SetContext` attaches it to the command.
- `configulator.FromContext[Config]` in `RunE` gets the Configulator back. `c.Load()` then merges defaults, the file, the environment and the flags that cobra parsed.

`SilenceErrors` and `SilenceUsage` stop cobra from printing the error and the usage text itself. The program prints the returned error once, in `main`.

The entry point passes the process environment and the real file reader:

<!-- docgen:code file=v2/examples/guides/cobra/main.go symbol=run -->
```go
func run(args []string, pitfall string, getenv configulator.Getenv, readFile func(string) ([]byte, error), out io.Writer) error {
	cmd := newCommand(pitfall, getenv, readFile)
	cmd.SetArgs(args)
	cmd.SetOut(out)
	cmd.SetErr(out)
	return cmd.Execute()
}
```
<!-- /docgen:code -->

With only the file in the working directory:

<!-- docgen:code file=v2/examples/guides/cobra/config.yaml -->
```yaml
log-level: debug
http:
  port: 9090
```
<!-- /docgen:code -->

<!-- docgen:output exec="cd v2/examples/guides/cobra && go run ." -->
```text
log-level = debug
http.host = localhost
http.port = 9090
token = (redacted)
```
<!-- /docgen:output -->

A flag replaces the file and the environment. `-l` and `-p` are the short tags, and the token never prints:

<!-- docgen:output exec="cd v2/examples/guides/cobra && MYAPP_LOG_LEVEL=warn go run . -p 7000 --token ***" -->
```text
log-level = warn
http.host = localhost
http.port = 7000
token = (redacted)
```
<!-- /docgen:output -->

`-c` picks another file, and a file that does not exist is an error:

<!-- docgen:output exec="cd v2/examples/guides/cobra && go run . -c nothing.yaml" -->
```text
myapp: config file nothing.yaml: open nothing.yaml: no such file or directory
```
<!-- /docgen:output -->

`--help` lists every flag with its default. The `token` flag has a default in the struct, and the help text leaves it out because the field is secret:

<!-- docgen:output exec="cd v2/examples/guides/cobra && go run . --help" -->
```text
Print the loaded config

Usage:
  myapp [flags]

Flags:
  -c, --config string       config file (default "config.yaml")
  -h, --help[=true|false]   help for myapp
      --http.host string    listen address (default "localhost")
  -p, --http.port uint16    listen port (default 8080)
  -l, --log-level string    log level (default "info")
      --token string        API token
```
<!-- /docgen:output -->

Cobra generates the completion scripts with `myapp completion bash`, `zsh`, `fish` and `powershell`. The config flags take part in completion. The hidden `__complete` command shows what a shell would offer:

<!-- docgen:output exec="cd v2/examples/guides/cobra && go run . __complete --http.po 2>&1" -->
```text
--http.port	listen port
:4
Completion ended with directive: ShellCompDirectiveNoFileComp
```
<!-- /docgen:output -->

`--config` completes file names, filtered to the extensions that have a decoder in `FileOptions.Decoders`:

<!-- docgen:output exec="cd v2/examples/guides/cobra && go run . __complete --config '' 2>&1" -->
```text
yaml
yml
:8
Completion ended with directive: ShellCompDirectiveFilterFileExt
```
<!-- /docgen:output -->

`cpflag.Bind` only registers flags and remembers the `FlagSet`. The values are read at `Load`, after cobra has parsed the command line, so the flags are the top layer. Errors from `Load` come back through `RunE` as ordinary errors, which lets the caller decide how to print them and which exit code to use. The Configulator travels in the command context because `RunE` gets the command and not the variables of `newCommand`. A subcommand reads it the same way, as described in [Use subcommands](subcommands.md).

#### Go pitfalls

**Printing the error twice.** Without `SilenceErrors`, cobra prints `Error: ...` and then `main` prints the same error again. This run sets `MYAPP_PITFALL=cobra-errors`, which turns `SilenceErrors` off:

<!-- docgen:output exec="cd v2/examples/guides/cobra && MYAPP_PITFALL=cobra-errors go run . --config nothing.yaml" -->
```text
Error: config file nothing.yaml: open nothing.yaml: no such file or directory
myapp: config file nothing.yaml: open nothing.yaml: no such file or directory
```
<!-- /docgen:output -->

**Forgetting `SetContext`.** `FromContext` returns an error when the context holds no Configulator for the type. This run sets `MYAPP_PITFALL=no-context`:

<!-- docgen:output exec="cd v2/examples/guides/cobra && MYAPP_PITFALL=no-context go run ." -->
```text
myapp: configulator: no Configulator[main.Config] in context
```
<!-- /docgen:output -->

**A flag value that does not parse.** Cobra and pflag reject it before `Load` runs, and the message comes from pflag:

<!-- docgen:output exec="cd v2/examples/guides/cobra && go run . --http.port=70000" -->
```text
myapp: invalid argument "70000" for "-p, --http.port" flag: must be a non-negative integer
```
<!-- /docgen:output -->

**Two flags with the same name or shorthand.** `Load` returns a `FlagConflictError`. See [Handle load errors](load-errors.md) for the message.

### Standard library flag

For a program that avoids third-party flag libraries, bind the config to the standard library `flag` package. The generator option `-flags std` writes the hooks, and `flags/std` binds them to a `flag.FlagSet`. The flags are the same as with pflag, with the differences of the standard library: no shorthands, single or double dashes, and bool flags that take a value only after `=`.

Choose the flag package with the `-flags` option of the generator:

<!-- docgen:code file=v2/examples/guides/stdflag/main.go symbol=Config -->
```go
type Config struct {
	Debug  bool   `name:"debug" default:"true" description:"verbose output"`
	Listen string `name:"listen" default:":8080" description:"listen address"`
	HTTP   HTTP   `name:"http"`
}
```
<!-- /docgen:code -->

<!-- docgen:code file=v2/examples/guides/stdflag/main.go symbol=HTTP -->
```go
type HTTP struct {
	Port uint16 `name:"port" default:"8080" description:"listen port"`
}
```
<!-- /docgen:code -->

The `go:generate` line is `//go:generate go tool configulator -type Config -flags std`. Run `go generate` and the generator writes `ConfigSchema` and `ConfigStdFlagHooks` into `config_configulator.go`. The generated file does not import pflag.

<!-- docgen:code file=v2/examples/guides/stdflag/main.go region=run -->
```go
func run(args []string, getenv configulator.Getenv, out io.Writer) error {
	fs := flag.NewFlagSet("myapp", flag.ContinueOnError)
	fs.SetOutput(out)

	c := configulator.New(ConfigSchema()).
		WithEnvironmentVariables(&configulator.EnvironmentVariableOptions{Prefix: "MYAPP_"}).
		WithFile(&configulator.FileOptions{Search: []string{"config.json"}}).
		WithEnviron(getenv)
	cstd.Bind(c, fs, ConfigStdFlagHooks(), nil)

	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("unexpected arguments %q", fs.Args())
	}
	cfg, err := c.Load()
	if err != nil {
		return err
	}
	_, err = fmt.Fprint(out, cfg.PrintConfig())
	return err
}
```
<!-- /docgen:code -->

`cstd.Bind` adds the flags to the `FlagSet` that the program passes in, then `fs.Parse` fills them. `Load` reads the parsed values as the top layer, after the file and the environment. The file layer has no `Decoders` set, so it reads JSON.

`--config` is added as well. It is the only way to name a config file on the command line, and it has no shorthand:

<!-- docgen:code file=v2/examples/guides/stdflag/config.json -->
```json
{
  "listen": "example.com:9000"
}
```
<!-- /docgen:code -->

<!-- docgen:output exec="cd v2/examples/guides/stdflag && go run ." -->
```text
debug = true
listen = example.com:9000
http.port = 8080
```
<!-- /docgen:output -->

The standard library accepts one or two dashes, `-http.port 9000`, `--http.port 9000` and `--http.port=9000`. Nested fields use the dotted name, as with pflag:

<!-- docgen:output exec="cd v2/examples/guides/stdflag && go run . --http.port=9000 -listen :9999" -->
```text
debug = true
listen = :9999
http.port = 9000
```
<!-- /docgen:output -->

The help text uses the standard library layout. Each flag shows its default and description:

<!-- docgen:output exec="cd v2/examples/guides/stdflag && go run . -help" -->
```text
Usage of myapp:
  -config string
    	config file (default "config.json")
  -debug
    	verbose output (default true)
  -http.port uint
    	listen port (default 8080)
  -listen string
    	listen address (default ":8080")
myapp: flag: help requested
```
<!-- /docgen:output -->

The `-help` output comes from `flag` itself, and the program then prints `flag: help requested`, because `ContinueOnError` returns `flag.ErrHelp`.

A bool flag is cleared with `-debug=false`:

<!-- docgen:output exec="cd v2/examples/guides/stdflag && go run . -debug=false" -->
```text
debug = false
listen = example.com:9000
http.port = 8080
```
<!-- /docgen:output -->

`-debug false` does not clear the flag. The standard library treats `-debug` as the whole flag and `false` as a positional argument, so the flag keeps its value, here the default of `true`. The program rejects leftover arguments, which shows the effect:

<!-- docgen:output exec="cd v2/examples/guides/stdflag && go run . -debug false" -->
```text
myapp: unexpected arguments ["false"]
```
<!-- /docgen:output -->

The standard library also stops parsing at the first argument that is not a flag, so a flag after a positional argument is not parsed. The same rule holds for any program that uses the `flag` package.

The generated code registers each field on the `FlagSet`. At `Load` it asks the `FlagSet` which flags were set on the command line, using `flag.Visit`, and applies only those. Presence is what makes layering work: a flag left at its default does not replace the file or the environment. The standard library has no shorthands, no persistent flags and no subcommands, and the generator rejects a `short` tag with `-flags std`. For subcommands, use [Use subcommands](subcommands.md) with cobra.

**Using `-c`.** A shorthand that works with pflag is an unknown flag here:

<!-- docgen:output exec="cd v2/examples/guides/stdflag && go run . -c config.json" -->
```text
flag provided but not defined: -c
Usage of myapp:
  -config string
    	config file (default "config.json")
  -debug
    	verbose output (default true)
  -http.port uint
    	listen port (default 8080)
  -listen string
    	listen address (default ":8080")
myapp: flag provided but not defined: -c
```
<!-- /docgen:output -->

**A `short` tag.** With `-flags std` the generator stops and names the field:

<!-- docgen:output exec="cd v2/examples/guides/stdflag/testdata/short && go generate" exit=1 -->
```text
configulator: name: short: tag is not supported with -flags=std (stdlib flag has no shorthands)
main.go:3: running "go": exit status 1
```
<!-- /docgen:output -->

**A value that does not parse.** The standard library message is short:

<!-- docgen:output exec="cd v2/examples/guides/stdflag && go run . -http.port abc" -->
```text
invalid value "abc" for flag -http.port: parse error
Usage of myapp:
  -config string
    	config file (default "config.json")
  -debug
    	verbose output (default true)
  -http.port uint
    	listen port (default 8080)
  -listen string
    	listen address (default ":8080")
myapp: invalid value "abc" for flag -http.port: parse error
```
<!-- /docgen:output -->

**A missing explicit file.** `-config` names one file, and it must exist:

<!-- docgen:output exec="cd v2/examples/guides/stdflag && go run . -config x.json" -->
```text
myapp: config file x.json: stat x.json: no such file or directory
```
<!-- /docgen:output -->

<!-- docgen:include repo=rust file=docs/guides/command-line-flags.md section=Rust level=2 -->
## Rust

### Declare the config

`short` gives a field a one-letter flag. `secret` keeps the value out of `--help`, error messages and `print_config`. `flag = "port"` on `listen-port` renames its level of the flag name, so the file key stays `http.listen-port` and the flag is `--http.port`. `flag = "-"` keeps a field out of the flags:

```rust
#[derive(Config, Debug)]
pub struct Server {
    #[configulator(
        name = "log-level",
        short = 'l',
        default = "info",
        description = "log level: debug, info, warn or error"
    )]
    pub log_level: String,

    #[configulator(name = "tags", description = "labels added to every record")]
    pub tags: Vec<String>,

    #[configulator(name = "http", nested)]
    pub http: ServerHttp,

    #[configulator(
        name = "token",
        default = "changeme",
        secret,
        description = "API token"
    )]
    pub token: String,

    #[configulator(
        name = "scratch-dir",
        flag = "-",
        default = "/var/tmp/myapp",
        description = "scratch directory, set only in the file"
    )]
    pub scratch_dir: String,
}
```

```rust
#[derive(Config, Debug)]
pub struct ServerHttp {
    #[configulator(
        name = "host",
        default = "localhost",
        description = "address to listen on"
    )]
    pub host: String,

    #[configulator(
        name = "listen-port",
        flag = "port",
        short = 'p',
        default = "8080",
        description = "port to listen on"
    )]
    pub port: u16,
}
```

### Turn on the flags

`with_cli_flags` takes a `CLIFlagOptions` with the separator that joins nested names, usually `.`. `with_cli_command` gives the program a name, a version and an about line. `with_cli_args` replaces the process arguments so this page's output does not depend on how it is run. It needs the `testing` feature, and a real program leaves it out:

```rust
let result = Configulator::<Server>::new()
    .with_cli_command(
        Command::new("myapp")
            .version("1.2.0")
            .about("Print the loaded config"),
    )
    .with_file(FileOptions {
        paths: vec!["config.yaml".into()],
        ..FileOptions::new(serde_loader(|s| serde_yaml_ng::from_str(s)))
    })
    .with_cli_flags(CLIFlagOptions {
        separator: ".".into(),
    })
    .with_cli_args(args)
    .load_without_validation();
```

`--help`, `--version` and a clap parse error come back as `ConfigulatorError::CLIError`. A real program calls `e.exit()` on it, which prints the text and exits with the right status. This program prints the text instead, so the output shows on the page.

```text
log-level = info
tags = []
http.host = localhost
http.listen-port = 8080
token = (redacted)
scratch-dir = /var/tmp/myapp
```

A flag replaces the file and the environment. `-l` and `-p` are the shorthands. The token is a secret, so `print_config` shows `(redacted)`:

```text
log-level = warn
tags = []
http.host = localhost
http.listen-port = 7000
token = (redacted)
scratch-dir = /var/tmp/myapp
```

The flag for `listen-port` is `--http.port`, because of `flag = "port"`. The old name is not a flag:

```text
error: unexpected argument '--http.listen-port' found

  tip: a similar argument exists: '--http.port'

Usage: myapp --http.port <http.port>

For more information, try '--help'.
```

### Help and version

`--help` lists every flag with its default and description. `token` has a default in the struct, and the help leaves it out because the field is secret. `scratch-dir` has no flag:

```text
Print the loaded config

Usage: myapp [OPTIONS]

Options:
  -c, --config <config>        config file [default: config.yaml]
  -l, --log-level <log-level>  log level: debug, info, warn or error [default: info]
      --tags <tags>            labels added to every record
      --http.host <http.host>  address to listen on [default: localhost]
  -p, --http.port <http.port>  port to listen on [default: 8080]
      --token <token>          API token
  -h, --help                   Print help
  -V, --version                Print version
```

`--version` exists only because the command has `.version(...)`:

```text
myapp 1.2.0
```

`--config` and `-c` come from the file layer, and the help shows the first search path as its default. See [Load a config file](https://github.com/USA-RedDragon/configulator-rs/blob/16bfa9d0a2185e20563a9b0562b45a9500d67bb4/docs/guides/load-a-config-file.md). A missing `-c` file is an error:

```text
error: config file nope.yaml: No such file or directory (os error 2)
```

### Bool flags

A bool flag takes a value only after `=`. `--debug` sets it, `--debug=false` clears it. The struct has a `debug` field with `short = 'd'` and a `color` field that defaults to true:

```rust
#[derive(Config, Debug)]
pub struct Switches {
    #[configulator(
        name = "debug",
        short = 'd',
        default = "false",
        description = "print debug output"
    )]
    pub debug: bool,

    #[configulator(name = "color", default = "true", description = "color the output")]
    pub color: bool,
}
```

```text
--debug: debug=true color=true
--debug=false: debug=false color=true
--color=false -d: debug=true color=false
--debug false: error: unexpected argument 'false' found
```

In `--debug false`, the flag is set and `false` is left over as the next argument. A command with no positional arguments rejects it, as the last line shows. Because a bool flag never takes the next argument, it cannot swallow a subcommand name.

### Lists

A list flag repeats, and it does not split at commas. `--tags a,b --tags c` is two elements, `a,b` and `c`. The line below prints them with a space between, so `a,b c` is two elements:

```text
log-level = info
tags = [a,b c]
http.host = localhost
http.listen-port = 8080
token = (redacted)
scratch-dir = /var/tmp/myapp
```

Splitting at commas is for default values and environment variables. See [Read environment variables](https://github.com/USA-RedDragon/configulator-rs/blob/16bfa9d0a2185e20563a9b0562b45a9500d67bb4/docs/guides/environment-variables.md).

### Completions

`Configulator::command()` returns the clap `Command` that the load parses, with every config flag. Pass it to `clap_complete`. This prints a fish script, which has one line for each flag:

```rust
let configulator = Configulator::<Server>::new()
    .with_file(FileOptions {
        paths: vec!["config.yaml".into()],
        ..FileOptions::new(serde_loader(|s| serde_yaml_ng::from_str(s)))
    })
    .with_cli_flags(CLIFlagOptions {
        separator: ".".into(),
    });
let mut command = configulator.command().expect("the command builds");
clap_complete::generate(Shell::Fish, &mut command, "myapp", &mut std::io::stdout());
```

```text
complete -c myapp -s c -l config -d 'config file' -r -F
complete -c myapp -s l -l log-level -d 'log level: debug, info, warn or error' -r
complete -c myapp -l tags -d 'labels added to every record' -r
complete -c myapp -l http.host -d 'address to listen on' -r
complete -c myapp -s p -l http.port -d 'port to listen on' -r
complete -c myapp -l token -d 'API token' -r
complete -c myapp -s h -l help -d 'Print help'
```

`Shell::Bash`, `Shell::Zsh`, `Shell::PowerShell` and `Shell::Elvish` print the other scripts. The `command` call returns an error when two flags clash.

### Pitfalls

**A value that does not parse.** The loader reports it, and the message names the key and the flag. Clap does not check the type:

```text
error: http.listen-port: cannot parse "eighty" from --http.port: invalid digit found in string
```

**An unknown flag.** Clap rejects it and suggests a close one:

```text
error: unexpected argument '--scratch-dir' found

Usage: myapp [OPTIONS]

For more information, try '--help'.
```

**Two fields of one struct with the same `short`.** This does not compile. The derive names the first field that has the letter:

```
error: short = 'p' is already used by field "listen"
 --> tests/ui/short-duplicate.rs:9:5
  |
9 |     peer: u16,
  |     ^^^^
```

**Two flags with the same name or shorthand at load.** The load returns `FlagConflict` and does not panic. It happens when two fields produce one long flag name, when two structs share a `short`, because each struct is checked on its own at compile time, or when a field and a custom arg on the command share a name or shorthand. The two ports here both use `flag = "port"`:

```rust
#[derive(Config, Debug)]
pub struct TwoPorts {
    #[configulator(name = "listen-port", flag = "port", default = "80")]
    pub listen: u16,

    #[configulator(name = "admin-port", flag = "port", default = "81")]
    pub admin: u16,
}
```

```text
flag "port" is already defined; rename one of them (flag = "name", FileOptions::flag_name) or skip the field with flag = "-"
```

A custom arg that takes a field's shorthand gives the other form of the message:

```text
flag "verbose": shorthand "v" is already used by flag "version"
```

**`-c`, `-h` and `-V`.** They are reserved. See [Names of keys, variables and flags](https://github.com/USA-RedDragon/configulator-rs/blob/16bfa9d0a2185e20563a9b0562b45a9500d67bb4/docs/concepts/naming.md).

### Related

- [Use subcommands](https://github.com/USA-RedDragon/configulator-rs/blob/16bfa9d0a2185e20563a9b0562b45a9500d67bb4/docs/guides/subcommands.md) for a command with several subcommands.
- [Derive attributes](../reference/rust/attributes.md) for `short`, `flag` and `secret`.
- [Builder methods](../reference/rust/builder.md) for `with_cli_flags`, `with_cli_command` and `command`.
- [Errors](../reference/rust/errors.md) for `CLIError`, `ParseError` and `FlagConflict`.
- [Layers and precedence](https://github.com/USA-RedDragon/configulator-rs/blob/16bfa9d0a2185e20563a9b0562b45a9500d67bb4/docs/concepts/layers.md) for the order of the layers.
<!-- /docgen:include -->
