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
