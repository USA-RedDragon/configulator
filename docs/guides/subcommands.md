# Use subcommands

Give a program with several subcommands one set of config flags that works before or after any subcommand. The flags are bound once, on the root command, and each subcommand keeps its own flags and arguments.

## How the flags are shared

The config flags belong to the root command and are inherited by every command below it. Whichever side of the subcommand name a config flag is written on, the same flag value receives it, so `myapp --http.port 9000 serve` and `myapp serve --http.port 9000` mean the same thing. The config file flag `--config` and every other config flag work the same way for each subcommand.

The help of each subcommand lists the config flags.

A flag that belongs to one subcommand stays with it. A second subcommand that does not declare it rejects it as an unknown flag. The same goes for positional arguments, which each subcommand defines for itself.

There is one config loader for the tree, so one config file, one environment prefix and one `--config` flag serve every subcommand. The flags are the top layer for each subcommand, as described in [Use command-line flags](command-line-flags.md) and [Layers and precedence](../concepts/layers.md). How the load and the subcommand dispatch fit together depends on the language.

## Related

- [Use command-line flags](command-line-flags.md) covers a single command, completion and help.
- [Names of keys, variables and flags](../concepts/naming.md) covers flag names.
- [Handle load errors](load-errors.md) lists the flag conflict error and the others.

## Go

Subcommands use cobra. Bind the flags to the root command's `PersistentFlags()`, and each subcommand reads the config through the context. The standard library `flag` package has no subcommands, so this guide applies to `flags/pflag` only.

### 1. Declare the config and the subcommands

The config is an ordinary struct:

<!-- docgen:code file=v2/examples/guides/subcommands/main.go symbol=Config -->
```go
type Config struct {
	LogLevel string `name:"log-level" default:"info" description:"log level"`
	HTTP     HTTP   `name:"http"`
}
```
<!-- /docgen:code -->

<!-- docgen:code file=v2/examples/guides/subcommands/main.go symbol=HTTP -->
```go
type HTTP struct {
	Host string `name:"host" default:"localhost" description:"listen address"`
	Port uint16 `name:"port" default:"8080" description:"listen port"`
}
```
<!-- /docgen:code -->

The program has two subcommands. `serve` has its own `--tls` flag, and `show` prints the loaded config.

### 2. Bind to PersistentFlags

<!-- docgen:code file=v2/examples/guides/subcommands/main.go region=root -->
```go
func newRoot(persistent bool, getenv configulator.Getenv) *cobra.Command {
	root := &cobra.Command{
		Use:           "myapp",
		Short:         "A program with subcommands",
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	serve := &cobra.Command{
		Use:   "serve",
		Short: "Print the address the server would listen on",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, err := load(cmd)
			if err != nil {
				return err
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "serve on %s:%d\n", cfg.HTTP.Host, cfg.HTTP.Port)
			return err
		},
	}
	serve.Flags().Bool("tls", false, "serve over TLS")

	show := &cobra.Command{
		Use:   "show [key]",
		Short: "Print the loaded config",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, err := load(cmd)
			if err != nil {
				return err
			}
			_, err = fmt.Fprint(cmd.OutOrStdout(), cfg.PrintConfig())
			return err
		},
	}
	root.AddCommand(serve, show)

	c := configulator.New(ConfigSchema()).
		WithEnvironmentVariables(&configulator.EnvironmentVariableOptions{Prefix: "MYAPP_"}).
		WithFile(&configulator.FileOptions{
			Search:   []string{"config.yaml"},
			Decoders: configulator.Decoders{".yaml": yaml.Unmarshal},
		}).
		WithEnviron(getenv)
	flags := root.Flags()
	if persistent {
		flags = root.PersistentFlags()
	}
	cpflag.Bind(c, flags, ConfigPFlagHooks(), nil)

	root.SetContext(c.WithContext(context.Background()))
	return root
}
```
<!-- /docgen:code -->

The `persistent` argument exists so the pitfall section can show both choices. The program that you ship has only the `PersistentFlags()` branch. Each subcommand loads the config through the context:

<!-- docgen:code file=v2/examples/guides/subcommands/main.go symbol=load -->
```go
func load(cmd *cobra.Command) (*Config, error) {
	c, err := configulator.FromContext[Config](cmd.Context())
	if err != nil {
		return nil, err
	}
	return c.Load()
}
```
<!-- /docgen:code -->

The context is set on the root command. Cobra passes it to the subcommand that runs, so `FromContext` works in every `RunE`.

### 3. Flags before or after the subcommand

The file sets `http.host`:

<!-- docgen:code file=v2/examples/guides/subcommands/config.yaml -->
```yaml
http:
  host: example.com
```
<!-- /docgen:code -->

A config flag works in front of the subcommand:

<!-- docgen:output exec="cd v2/examples/guides/subcommands && go run . --http.port 9000 serve" -->
```text
serve on example.com:9000
```
<!-- /docgen:output -->

It works after the subcommand too, together with the flags of that subcommand:

<!-- docgen:output exec="cd v2/examples/guides/subcommands && go run . serve --tls --http.port=9001" -->
```text
serve on example.com:9001
```
<!-- /docgen:output -->

`--config` and the other flags work for every subcommand:

<!-- docgen:output exec="cd v2/examples/guides/subcommands && go run . show -c config.yaml --log-level debug" -->
```text
log-level = debug
http.host = example.com
http.port = 8080
```
<!-- /docgen:output -->

A flag that belongs to one subcommand stays with it. `show` has no `--tls`:

<!-- docgen:output exec="cd v2/examples/guides/subcommands && go run . show --tls" -->
```text
myapp: unknown flag: --tls
```
<!-- /docgen:output -->

### 4. Help lists them as Global Flags

Cobra prints persistent flags of a parent in a separate group. The subcommand's own flags come first:

<!-- docgen:output exec="cd v2/examples/guides/subcommands && go run . serve --help" -->
```text
Print the address the server would listen on

Usage:
  myapp serve [flags]

Flags:
  -h, --help[=true|false]   help for serve
      --tls[=true|false]    serve over TLS

Global Flags:
  -c, --config string      config file (default "config.yaml")
      --http.host string   listen address (default "localhost")
      --http.port uint16   listen port (default 8080)
      --log-level string   log level (default "info")
```
<!-- /docgen:output -->

On the root command the same flags are listed under Flags:

<!-- docgen:output exec="cd v2/examples/guides/subcommands && go run . --help" -->
```text
A program with subcommands

Usage:
  myapp [command]

Available Commands:
  completion  Generate the autocompletion script for the specified shell
  help        Help about any command
  serve       Print the address the server would listen on
  show        Print the loaded config

Flags:
  -c, --config string       config file (default "config.yaml")
  -h, --help[=true|false]   help for myapp
      --http.host string    listen address (default "localhost")
      --http.port uint16    listen port (default 8080)
      --log-level string    log level (default "info")

Use "myapp [command] --help" for more information about a command.
```
<!-- /docgen:output -->

A flag in `PersistentFlags()` is inherited by every command below the one that owns it. When cobra parses `serve --http.port 9000`, it merges the persistent flags of the parents into the flag set of `serve`, so the same pflag value receives the number on either side of the subcommand name. `Load` reads those values afterward.

### Go pitfalls

**Binding to `Flags()`.** Flags in `cmd.Flags()` belong to that command only. A subcommand does not inherit them, so the flag is unknown there. This run sets `MYAPP_FLAT=1`, which binds to `root.Flags()`:

<!-- docgen:output exec="cd v2/examples/guides/subcommands && MYAPP_FLAT=1 go run . serve --http.port 9000" -->
```text
myapp: unknown flag: --http.port
```
<!-- /docgen:output -->

A flag placed before the subcommand name fails the same way, because the subcommand that runs does not have the flag:

<!-- docgen:output exec="cd v2/examples/guides/subcommands && MYAPP_FLAT=1 go run . --http.port 9000 show" -->
```text
myapp: unknown flag: --http.port
```
<!-- /docgen:output -->

Bind to `PersistentFlags()` on the root command, once. One Configulator then serves the whole tree. Each subcommand calls `Load` when it runs, and the loaded config is not shared between subcommands. If the flags are bound so that only the root command owns them, a subcommand does not inherit them, as the two failures above show.

See [Package flags/pflag](../reference/go/pflag.md) for `Bind`.

<!-- docgen:include repo=rust file=docs/guides/subcommands.md section=Rust level=2 -->
## Rust

### Declare the config and the subcommands

The config is a struct that derives `Config`:

```rust
#[derive(Config, Debug)]
pub struct ToolConfig {
    #[configulator(
        name = "port",
        short = 'p',
        default = "8080",
        description = "port to listen on"
    )]
    pub port: u16,

    #[configulator(name = "db", nested)]
    pub db: Db,
}
```

```rust
#[derive(Config, Debug)]
pub struct Db {
    #[configulator(
        name = "url",
        default = "sqlite://example.db",
        description = "database URL"
    )]
    pub url: String,
}
```

The subcommands live on the clap `Command` that you give to `with_cli_command`. Configulator adds the config flags to it. `serve` takes a positional name, and `migrate` takes its own `--dry-run` flag:

```rust
let cmd = Command::new("tool")
    .subcommand(Command::new("serve").arg(Arg::new("name")))
    .subcommand(
        Command::new("migrate").arg(
            Arg::new("dry-run")
                .long("dry-run")
                .action(ArgAction::SetTrue),
        ),
    );
```

### One load before dispatch

`load_with_matches` parses the arguments, loads the config once, and returns the config with the clap matches. It turns on the flag layer with `.` as the separator. Add `with_cli_flags` to set another separator. The program then matches on the subcommand:

```rust
let result = Configulator::<ToolConfig>::new()
    .with_cli_command(cmd)
    .with_cli_args(args)
    .load_with_matches();
```

```rust
match matches.subcommand() {
    Some(("serve", sub)) => {
        let name = sub
            .get_one::<String>("name")
            .map_or("(none)", |n| n.as_str());
        println!("serve {name} on port {}", config.port);
    }
    Some(("migrate", sub)) => {
        println!(
            "migrate {}, dry run: {}",
            config.db.url,
            sub.get_flag("dry-run")
        );
    }
    _ => println!("no subcommand"),
}
```

The config is loaded once, whatever subcommand runs, so the same file, environment prefix and `--config` serve every subcommand.

```text
serve web on port 8080
```

### Flags before or after the subcommand

Every config flag, and `--config`, is global. It works on either side of the subcommand name, and together with the flags of the subcommand:

```text
serve (none) on port 9000
```

```text
serve (none) on port 9001
```

```text
migrate sqlite://other.db, dry run: true
```

A flag that belongs to one subcommand stays with it. `serve` has no `--dry-run`:

```text
error: unexpected argument '--dry-run' found

  tip: to pass '--dry-run' as a value, use '-- --dry-run'

Usage: tool serve [OPTIONS] [name]

For more information, try '--help'.
```

A config section that only one subcommand reads is a normal `nested` struct. Its flags are accepted on every subcommand, and the generated docs list it with the rest.

### Help lists the config flags

The help of each subcommand lists the config flags in the same Options group as its own flags. The config flags are not in a separate group:

```text
Usage: tool serve [OPTIONS] [name]

Arguments:
  [name]  

Options:
  -p, --port <port>      port to listen on [default: 8080]
      --db.url <db.url>  database URL [default: sqlite://example.db]
  -h, --help             Print help
```

### With clap derive

With clap derive, pass `Cli::command()` to `with_cli_command`. Then run `Cli::from_arg_matches` on the matches that come back. The extra config args are ignored by it:

```rust
use clap::{Parser, Subcommand};

#[derive(Parser, Debug)]
#[command(name = "tool", about = "A tool with subcommands")]
pub struct Cli {
    #[command(subcommand)]
    pub command: Commands,
}

#[derive(Subcommand, Debug)]
pub enum Commands {
    /// Print the address the server would listen on
    Serve {
        /// Serve over TLS
        #[arg(long)]
        tls: bool,
    },
    /// Print the database the migration would use
    Migrate {
        /// The migration to run
        name: String,
    },
}
```

```rust
let (config, matches) = match Configulator::<ToolConfig>::new()
    .with_cli_command(Cli::command())
    .with_cli_args(args)
    .load_with_matches()
{
    Ok(loaded) => loaded,
    Err(ConfigulatorError::CLIError(e)) => {
        print!("{}", e.render());
        return;
    }
    Err(e) => {
        println!("error: {e}");
        return;
    }
};
let cli = Cli::from_arg_matches(&matches).expect("the matches fit the command");
```

```rust
match cli.command {
    Commands::Serve { tls } => println!("serve on port {}, tls: {tls}", config.port),
    Commands::Migrate { name } => println!("migrate {name} on {}", config.db.url),
}
```

```text
serve on port 1, tls: true
```

```text
migrate 001 on sqlite://other.db
```

Clap checks the derive types, so a missing argument is a clap error and comes back as `CLIError`:

```text
error: the following required arguments were not provided:
  <NAME>

Usage: tool migrate <NAME>

For more information, try '--help'.
```

To parse the arguments yourself, parse `Configulator::command()` with clap, dispatch, and pass the root matches or the matches of a subcommand to `with_matches`. Config flags are global, so they are in both. `with_matches` reads the flags from those matches and does not parse the arguments again.

### Pitfalls

**A subcommand arg that reuses a config flag.** A long name or shorthand that a config flag has, or `-c`, `-h` or `-V`, is a `FlagConflict` at load, even when the arg is on a subcommand. Here `serve` has `--port` and `-p`, and the config has both:

```rust
let result = Configulator::<ToolConfig>::new()
    .with_cli_command(
        Command::new("tool")
            .subcommand(Command::new("serve").arg(Arg::new("port").long("port").short('p'))),
    )
    .with_cli_args(vec!["serve".into()])
    .load_with_matches();
```

```text
error: flag "port" is already defined; rename one of them (flag = "name", FileOptions::flag_name) or skip the field with flag = "-"
```

Rename the config flag with `flag = "name"`, or rename the subcommand arg.

**Passing the commands to `Configulator::load`.** `load` does not return the matches. Use `load_with_matches` when the program has subcommands.

### Related

- [Use command-line flags](https://github.com/USA-RedDragon/configulator-rs/blob/16bfa9d0a2185e20563a9b0562b45a9500d67bb4/docs/guides/command-line-flags.md) for a single command, completions and help.
- [Builder methods](../reference/rust/builder.md) for `load_with_matches` and `with_matches`.
- [Errors](../reference/rust/errors.md) for `CLIError` and `FlagConflict`.
- [Names of keys, variables and flags](https://github.com/USA-RedDragon/configulator-rs/blob/16bfa9d0a2185e20563a9b0562b45a9500d67bb4/docs/concepts/naming.md) for flag names.
<!-- /docgen:include -->
