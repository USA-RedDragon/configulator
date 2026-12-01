# Layers and precedence

A config value comes from one of four layers. When more than one layer sets a field, the layer later in this list wins:

1. Defaults declared on each field.
2. The config file.
3. Environment variables.
4. Command-line flags.

The flags are parsed before the file is read, because they can name the file with `--config`, but their values are applied last.

## How layers combine

- Nested structs merge field by field. A layer changes only the fields it sets, so a file that sets `http.port` leaves `http.host` at its default.
- Scalars and lists replace the lower value. A list from a higher layer replaces the whole list below it and never appends.
- A layer sets a field when the field is present in it. A file key counts when it is in the file, an environment variable counts when it exists, and a flag counts when it is on the command line. An explicit zero, such as `port: 0` in a file, stays zero. A value is never treated as unset because it equals a default or a zero.
- `null` in a config file counts as absent.
- A field that no layer sets and that has no default keeps the zero value of its type.
- What a failed load returns depends on the language. The Go section below gives the Go behavior.

These rules come from the shared [spec](spec.md). For a walk through them with real output, see [Your first config](../start/02-first-config.md).

## Go

`configulator.New` takes the generated schema and returns a `*Configulator`. Each layer other than the defaults is added with a `With` method, and `Load` applies them in the order above:

<!-- docgen:doc pkg=. name=Configulator -->
Configulator loads a config of type C from defaults, a config file, environment variables and flags, in increasing order of precedence.
<!-- /docgen:doc -->

<!-- docgen:code file=v2/examples/all/main.go symbol=main -->
```go
func main() {
	cmd := &cobra.Command{Use: "all", RunE: run, SilenceUsage: true}

	c := configulator.New(ConfigSchema()).
		WithEnvironmentVariables(&configulator.EnvironmentVariableOptions{
			Prefix: "MYAPP_", Separator: "_",
		}).
		WithFile(&configulator.FileOptions{
			Search:   []string{"config.yaml"},
			Decoders: configulator.Decoders{".yaml": yaml.Unmarshal},
		})
	cpflag.Bind(c, cmd.Flags(), ConfigPFlagHooks(), nil)

	cmd.SetContext(c.WithContext(context.Background()))
	if err := cmd.Execute(); err != nil {
		panic(err)
	}
}
```
<!-- /docgen:code -->

In Go, when `Load` fails, the config that comes back holds the defaults plus every layer that finished, and a layer that fails part way adds nothing. The methods can be called in any order. `Default` returns the defaults alone, which is useful in tests:

<!-- docgen:doc pkg=. name=Configulator.Default -->
Default returns the configuration with only the defaults layer applied.
<!-- /docgen:doc -->

<!-- docgen:doc pkg=. name=Configulator.Load -->
Load reads the configuration from defaults, files, environment variables and flags, then calls Validate if C implements Validator. On error it returns the config as loaded so far, without the layer that failed.
<!-- /docgen:doc -->

<!-- docgen:include repo=rust file=docs/concepts/layers.md section=Rust level=2 -->
## Rust

### One key from each layer

This program loads five keys. The file sets `host`, `port` and `workers`, an environment variable sets `port`, a flag sets `log-level`, and the default of `tags` is left alone:

```yaml
host: example.com
port: 9000
workers: 0
```

```rust
let result = Configulator::<Layered>::new()
    .with_file(FileOptions {
        explicit: Some("docs-examples/data/layers.yaml".into()),
        ..FileOptions::new(serde_loader(|s| serde_yaml_ng::from_str(s)))
    })
    .with_environment_variables(EnvironmentVariableOptions {
        prefix: "MYAPP_".into(),
        separator: "_".into(),
    })
    .with_env_vars(HashMap::from([(
        "MYAPP_PORT".to_string(),
        port.to_string(),
    )]))
    .with_cli_flags(CLIFlagOptions {
        separator: ".".into(),
    })
    .with_cli_args(vec!["--log-level".into(), "debug".into()])
    .load_with_report();
```

`load_with_report` returns the config and a `Report`. The report has one origin for each key: the layer that set the final value and a detail, which is the file path, the variable name, the flag or `default tag`:

```text
log-level = debug
host = example.com
port = 9001
tags = [a b]
workers = 0
host: File docs-examples/data/layers.yaml
log-level: Cli --log-level
port: Env MYAPP_PORT
tags: Default default tag
workers: File docs-examples/data/layers.yaml
```

Read the output from the bottom layer up:

- `port` is in the file and in the environment. The environment wins, so the origin is `MYAPP_PORT`.
- `log-level` has a default and a flag. The flag wins.
- `workers: 0` in the file stays `0`. A zero is a value, not a missing key.
- `tags` is set by no layer above the defaults, so its origin is `default tag`.

The load applies the layers in this order whatever the order of the `with_` calls. A layer you do not turn on is skipped. With no `with_cli_flags`, the load never reads the program's arguments. See [Builder methods](../reference/rust/builder.md) for each method and for the `Report` type.

### A failed load returns no config

In Rust, `load` returns `Result<C, ConfigulatorError>`. On `Err` there is no partial config to read. A layer that fails stops the load, and the error says which value failed. Here the same program gets a bad port from the environment:

```text
error: port: cannot parse "eighty" from MYAPP_PORT: invalid digit found in string
```

To read the defaults without loading any other layer, for example in a test, call `Configulator::defaults()`. It does not check `required` fields or run `Validate`.

### Related

- [Builder methods](../reference/rust/builder.md) lists every method and the `Report`.
- [Errors](../reference/rust/errors.md) lists every error a load returns.
- [Derive attributes](../reference/rust/attributes.md) covers `default`, `required` and the rest.
<!-- /docgen:include -->
