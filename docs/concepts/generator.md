# How the loading code is made

configulator reads your config struct at build time and produces the code that loads it. At run time nothing inspects types: the produced code assigns each field by name, checks each default, and reads each environment variable and flag directly.

## What is read

The tool walks the fields of the struct. For each field it reads the declared name, default, description and options such as required and secret, checks the type, and decides how each layer reaches it. The same field list is the source of the other outputs: a schema of the config file, a sample config and a table of the options. Because they come from one walk, the loading code and the docs cannot disagree.

## What it makes

- A schema value that the loader takes, with the functions that apply defaults, apply environment variables, decode a file and list the required fields.
- Flag hooks, for the flag parser that you chose.
- A method that prints every field as `path = value` and shows secret fields as redacted.
- A mirror of the struct for the config file layer in which every field can be absent, so a field missing from a file can be told from a field set to its zero value.

## Why build time

- A mistake in a declaration fails the build, not production. A bad default, a duplicate shorthand, an empty default and a collection with an environment name are all errors at generation.
- The loading code is plain code that you can read, step through and test.
- A layer sets a field by presence, never by comparing a value to the default. See [Layers and precedence](layers.md).

## Go

In Go the tool is the `configulator` command, run by `go generate`. It writes `<type>_configulator.go` next to the struct, with `ConfigSchema()`, the flag hooks `ConfigPFlagHooks()` or `ConfigStdFlagHooks()` chosen by `-flags`, and a `PrintConfig` method. The mirror struct is the shadow. The file starts with a `Code generated` line, so linters and `go vet` treat it as generated. Commit it, and run `go generate` again after every change to the struct.

The config type needs a `Validate() error` method, or the option `-no-validate`. The rest is a few calls: `configulator.New`, `WithFile`, `WithEnvironmentVariables`, a flag `Bind`, and `Load`. See [Your first config](../start/02-first-config.md).

The generated file imports `github.com/USA-RedDragon/configulator/v2/impl`, which holds helpers that only generated code uses. That package is not public API. Keep the generator and the library at one version, which `go get -tool` does for you, and regenerate after you upgrade. See [Versioning and compatibility](../project/versioning.md) and, for every option, [The configulator command](../reference/go/command-line.md).
