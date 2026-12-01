# Use subcommands

Give a program with several subcommands one set of config flags that works before or after any subcommand. The flags are bound once, on the root command, and each subcommand keeps its own flags and arguments.

## How the flags are shared

The config flags belong to the root command and are inherited by every command below it. Whichever side of the subcommand name a config flag is written on, the same flag value receives it, so `myapp --http.port 9000 serve` and `myapp serve --http.port 9000` mean the same thing. The config file flag `--config` and every other config flag work the same way for each subcommand.

In the help text, the flags of a subcommand are shown first, and the config flags inherited from the root command are shown in a separate group of global flags. On the root command itself they are listed with its other flags.

A flag that belongs to one subcommand stays with it. A second subcommand that does not declare it rejects it as an unknown flag. The same goes for positional arguments, which each subcommand defines for itself.

There is one config loader for the tree, so one config file, one environment prefix and one `--config` flag serve every subcommand. The flags are the top layer for each subcommand, as described in [Use command-line flags](command-line-flags.md) and [Layers and precedence](../concepts/layers.md). Each subcommand loads the config when it runs, and the loaded config is not shared between subcommands.

## What goes wrong when the flags belong to the root command only

If the config flags are bound so that only the root command owns them, a subcommand does not inherit them. A config flag written after the subcommand name is an unknown flag. A config flag written before the subcommand name also fails, because the command that runs is the subcommand, and the subcommand does not have the flag. Bind the flags once, on the part of the root command that child commands inherit.

## Related

- [Use command-line flags](command-line-flags.md) covers a single command, completion and help.
- [Names of keys, variables and flags](../concepts/naming.md) covers flag names.
- [Handle load errors](load-errors.md) lists the flag conflict error and the others.
- [Package flags/pflag](../reference/go/pflag.md) is the reference for `Bind`.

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

Bind to `PersistentFlags()` on the root command, once. One Configulator then serves the whole tree.
