# Install

In this step you add configulator to your project.

## What you add

configulator has two parts. The library loads the config: it reads the defaults, the file, the environment variables and the flags, merges them and validates the result. The generator reads your config struct and writes the code that connects the struct to those layers, so nothing inspects types at run time.

Both parts have the same version, and you pin that version in the project, so a build, a pre-commit hook and CI all use the same generator.

JSON config files need no extra library. For YAML and TOML you pick a decoder library and register it for the file extension.

The steps for your language follow.

## Go

### Requirements

configulator v2 needs Go <!-- docgen:gomod field=go file=v2/go.mod -->`1.27`<!-- /docgen:gomod --> or later. The generator and the library have the same version.

### Add the library and the generator

In your module, run:

```sh
go get github.com/USA-RedDragon/configulator/v2
go get -tool github.com/USA-RedDragon/configulator/v2/cmd/configulator
```

The first command adds the library. The second records the generator as a tool in your `go.mod`, so `go tool configulator` runs the version that matches the library. Pre-commit hooks and CI that run `go tool configulator` use the same version too.

To pin a release, add `@` and a version to each path, such as <!-- docgen:text text="`@{configulator}`" -->`@v2.6.0`<!-- /docgen:text -->.

The module path of the library is <!-- docgen:gomod field=module file=v2/go.mod -->`github.com/USA-RedDragon/configulator/v2`<!-- /docgen:gomod -->. The module at the root of the repository, with no `/v2`, is v1. It uses reflection and gets bug fixes only, so new code should use v2.

### Add a decoder for your file format

JSON files work with no extra library. YAML and TOML files need a decoder that you register, so add the library you prefer. The examples on this site use:

```sh
go get github.com/goccy/go-yaml
go get github.com/pelletier/go-toml/v2
```

See [Load a config file](../guides/load-a-config-file.md) and [Use JSON, YAML or TOML files](../guides/file-formats.md).

### Check the generator

Print its usage to confirm that the tool runs:

```sh
go tool configulator -h
```

The flags are listed in [The configulator command](../reference/go/command-line.md).

### Next

[Your first config](02-first-config.md) writes a config struct, generates the loader and runs it.
