# The configulator command

The command at `github.com/USA-RedDragon/configulator/v2/cmd/configulator`. It reads a config struct and writes the loading code, or prints a schema, a sample config or a table of the options. Run it with `go tool configulator` after `go get -tool`, or from a `go:generate` line.

## Usage

<!-- docgen:usage cmd=v2/cmd/configulator -->
```text
Usage of configulator:
  -check
    	with -markdown-file or -sample-file, change nothing and exit 1 if the file is out of date
  -config-flag string
    	the app's config file flag name (FileOptions.FlagName), so fields can't collide with it; empty if it has none (default "config")
  -config-shorthand string
    	the app's config file flag shorthand (FileOptions.Shorthand), so short: tags can't collide with it; empty if it has none (default "c")
  -dir string
    	directory of the package that declares -type (default ".")
  -env-prefix string
    	env var prefix shown in -markdown output (verbatim)
  -env-separator string
    	env var separator shown in -markdown output (default "_")
  -flag-separator string
    	flag separator shown in -markdown output (default ".")
  -flags string
    	flag adapter: pflag | std | none (default "pflag")
  -format string
    	sample format: yaml (commented) | json | toml (default "yaml")
  -markdown
    	print a Markdown reference table of every key to stdout instead of generating
  -markdown-file string
    	with -markdown, write the table between the <!-- configulator:begin --> and <!-- configulator:end --> markers in this file instead of stdout
  -no-validate
    	allow a config type without Validate() error
  -output string
    	output file (default <type>_configulator.go)
  -sample
    	print a sample config to stdout instead of generating (see -format)
  -sample-file string
    	with -sample, write the sample to this file instead of stdout
  -schema
    	print a JSON Schema to stdout instead of generating
  -type string
    	config root type (required)
```
<!-- /docgen:usage -->

## Modes

- With only `-type`, it writes the loading code to `<type>_configulator.go`, in lower case, or to the `-output` file.
- `-schema` prints a JSON Schema instead. It rejects unknown keys the way `StrictJSON` does. For YAML or TOML, use the strict mode of the decoder to match.
- `-sample` prints a sample config instead. `-format` picks `yaml`, the default, `json` or `toml`. `-sample-file` writes it to a file, such as `config.example.yaml`.
- `-markdown` prints a Markdown table of every option instead. `-markdown-file` writes it between the `<!-- configulator:begin -->` and `<!-- configulator:end -->` markers of a file. `-env-prefix`, `-env-separator` and `-flag-separator` set how names are shown, and should match the program.
- `-check`, with `-markdown-file` or `-sample-file`, changes nothing and exits 1 when the file is out of date.

## Exit status

The command exits 0 on success. It exits 1 when `-check` finds a stale file or when the config type has an error, and 2 when the options are wrong, such as `-markdown-file` with no `-markdown`. Errors print as `configulator:` and a message. See [Fix problems](../../troubleshooting.md).

## Flags that must match the program

| Generator flag | Program setting |
|---|---|
| `-flags` | The flag package that the program binds: `pflag`, `std` or `none` |
| `-config-flag` | `FileOptions.FlagName` |
| `-config-shorthand` | `FileOptions.Shorthand` |
| `-env-prefix` | `EnvironmentVariableOptions.Prefix` |
| `-env-separator` | `EnvironmentVariableOptions.Separator` |
| `-flag-separator` | `Options.Separator` of the flag package |
