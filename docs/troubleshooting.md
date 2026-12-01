# Fix problems

A message from configulator names the layer and the field that failed. Find the problem below, then follow the fix. The messages are produced by running real programs, and the exact text for Go is in the Go section at the end of the page.

## Two flags have the same name

A config field and another flag use the same name or shorthand. The loader reports a conflict error and does not panic. Rename the flag of the field, skip the field, or change the name of the config file flag.

## A config file has an unknown key

The file decoder rejects a key that no field has, or ignores it, depending on the format and the decoder. The message names the dotted path of the key. Fix the spelling in the file, or choose a decoder that allows extra keys.

## The config file is missing

A file named with the `--config` flag, or named explicitly in the options, must exist, and there is no fallback to the search paths. A search path that does not exist is skipped without an error, unless the options require that a file be found. Search paths are relative to the working directory of the program, not to the binary.

## An environment variable does not parse

A value that cannot become the field type is a parse error that names the field, the variable and the underlying error. For a secret field the message shows a redacted value. Fix the value.

## An environment variable has no effect

The name is the prefix, then each level in upper case with `-` as `_`, joined by the separator. A program with the prefix `MYAPP_` ignores `HTTP_PORT`. A separator that differs from the one your deployment uses gives different names, such as `MYAPP_HTTP__PORT`. Print the table of names to compare. See [Names of keys, variables and flags](concepts/naming.md).

## A required setting is missing

Set the field in a file, with its environment variable or with its flag. The message names the dotted path of the field. An empty file sets nothing, and an empty value from the environment counts as set.

## The generator rejects a declaration

The generator stops on an empty default, a shorthand that is reserved for the config file flag or for help, a missing validation method, and other declaration mistakes. Each message names the field. If your program renames the config file flag or its shorthand, pass the same value to the generator.

## The README or sample config is stale

The check mode exits 1 and prints the command that fixes the file. Run that command and commit the result. See [Check docs in CI and pre-commit](guides/check-docs-in-ci.md).

## The generated code is out of date

After you change a struct, or upgrade configulator, run the generator again and commit its output. The generated code and the library must come from the same version.

## Go

The text below is real: each block is the output of a program in `v2/examples/guides/problems`, of the generator, or of the examples. The error types are listed in [Error types](reference/go/errors.md).

### A flag is already defined

A config field and another flag use the same name, so pflag would panic. `Bind` returns a `FlagConflictError` through `Load` instead:

<!-- docgen:output exec="cd v2/examples/guides/problems && go run . flag-conflict" -->
```text
*configulator.FlagConflictError
flag "http.port" is already defined; rename one of them (flag:"name" tag, FileOptions.FlagName) or skip the field with flag:"-"
```
<!-- /docgen:output -->

Fix it by renaming the field flag with a `flag:"name"` tag, or by skipping it with `flag:"-"`. If the clash is with the config file flag, set `FileOptions.FlagName`. The same error is returned for a duplicate shorthand.

### An unknown key in a config file

The default JSON decoder rejects keys that no field has. Here the file has `hots` where the field is `host`:

<!-- docgen:output exec="cd v2/examples/guides/problems && go run . unknown-key" -->
```text
*configulator.DecodeError
decoding unknown-key.json: http.hots: unknown key
```
<!-- /docgen:output -->

Fix the spelling in the file. To allow extra keys in JSON, register `jsonv2.Lenient` for `.json`. YAML and TOML decoders reject or ignore unknown keys by their own rules. See [Use JSON, YAML or TOML files](guides/file-formats.md).

### The config file is missing

A file named with `--config`, or with `FileOptions.Explicit`, must exist. There is no fallback to the search paths:

<!-- docgen:output exec="cd v2/examples/guides/problems && go run . missing-file" -->
```text
*configulator.MissingFileError
config file absent.json: stat absent.json: no such file or directory
```
<!-- /docgen:output -->

A search path that does not exist is skipped without an error. If a file must exist, set `RequireFound`, which gives a different error when no search path matches:

<!-- docgen:output exec="cd v2/examples/guides/problems && go run . no-file" -->
```text
*configulator.NoFileFoundError
no config file found; searched [absent.json]
```
<!-- /docgen:output -->

Search paths are relative to the working directory of the program, not to the binary.

### An environment variable does not parse

A value that cannot become the field type is a `ParseError` that names the field, the variable and the underlying error:

<!-- docgen:output exec="cd v2/examples/guides/problems && MYAPP_HTTP_PORT=eighty go run . bad-env" -->
```text
*configulator.ParseError
http.port: cannot parse "eighty" from MYAPP_HTTP_PORT: strconv.ParseUint: parsing "eighty": invalid syntax
```
<!-- /docgen:output -->

Fix the value. For a field tagged `secret:"true"` the message shows `(redacted)` in place of the value.

### An environment variable has no effect

The name is the prefix, then each level in upper case with `-` as `_`, joined by the separator. A program that sets the prefix `MYAPP_` ignores `HTTP_PORT`. Before v2.4.0 the separator default was `__`, so `MYAPP_HTTP__PORT` was the name. Print the names of your config with the table of the generator:

<!-- docgen:configulator pkg=internal/exampleconfig type=Config env=MYAPP_ -->
| Key         | Type    | Default     | Environment       | Flag          | Description                      |
|-------------|---------|-------------|-------------------|---------------|----------------------------------|
| `log-level` | string  | `info`      | `MYAPP_LOG_LEVEL` | `--log-level` | log level                        |
| `timeout`   | string  | `30s`       | `MYAPP_TIMEOUT`   | `--timeout`   | request timeout                  |
| `http.host` | string  | `localhost` | `MYAPP_HTTP_HOST` | `--http.host` | listen address                   |
| `http.port` | integer | `8080`      | `MYAPP_HTTP_PORT` | `--http.port` | listen port                      |
| `db.url`    | string  |             | `MYAPP_DB_URL`    | `--db.url`    | database URL (required) (secret) |
<!-- /docgen:configulator -->

See [Names of keys, variables and flags](concepts/naming.md).

### A required setting is missing

<!-- docgen:output exec="scripts/docs-run.sh -x 1 v2/examples/guides/firstconfig go run . --config /dev/null" -->
```text
db.url: required but not set by any layer
```
<!-- /docgen:output -->

Set the field in a file, with the environment variable or with the flag. The message names the dotted path of the field.

### The generator rejects short:"c"

The config file flag takes `-c`, and `-h` belongs to help, so a `short` tag cannot use either:

<!-- docgen:output exec="scripts/docs-run.sh -x 1 v2/examples/guides/problems go tool configulator -dir ./bad/shortc -type Config" -->
```text
configulator: count: short:"c" is the config file flag's shorthand (-c, --config); pick another letter, or set FileOptions.Shorthand and pass the same letter with -config-shorthand
```
<!-- /docgen:output -->

Pick another letter. If your program sets `FileOptions.Shorthand` or `FileOptions.FlagName`, pass the same value to the generator with `-config-shorthand` or `-config-flag`.

### The generator rejects an empty default

<!-- docgen:output exec="scripts/docs-run.sh -x 1 v2/examples/guides/problems go tool configulator -dir ./bad/emptydefault -type Config" -->
```text
configulator: Config.Name: empty default:"" tag; remove it
```
<!-- /docgen:output -->

Remove the tag. A field with no default starts at the zero value of its type.

### The generator wants a Validate method

<!-- docgen:output exec="scripts/docs-run.sh -x 1 v2/examples/guides/problems go tool configulator -dir ./bad/novalidate -type Config" -->
```text
configulator: Config: no Validate() error method; add one or pass -no-validate
```
<!-- /docgen:output -->

Add `func (c Config) Validate() error`, or pass `-no-validate`. See [Validate a config](guides/validate.md).

### The README or example config is stale

`-check` exits 1 and prints the command that fixes the file. Here a copy of the README table has a changed description:

<!-- docgen:output exec="cd v2/examples/guides/firstconfig && sed 's/listen port/listen PORT/' README.md > stale.md && go tool configulator -type Config -markdown -markdown-file stale.md -env-prefix MYAPP_ -check; echo exit status $?; rm stale.md" -->
```text
exit status 1
```
<!-- /docgen:output -->

Run the command that the message shows, and commit the result. See [Check docs in CI and pre-commit](guides/check-docs-in-ci.md).

### Generated code is out of date

If the build fails after you change a struct or upgrade configulator, run `go generate ./...` and commit `config_configulator.go`. The generated file and the library must come from the same version, which `go get -tool` keeps in step.
