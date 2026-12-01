# Struct tags

Every tag that the generator reads on a config field.

## Summary

<!-- docgen:doc pkg=. section="Struct tags" -->
  - name:"key" is the key in files, env and flags. It falls back to the json or yaml tag.
  - default:"value" is the default. The generator checks it, except on a type with its own UnmarshalText, which Load parses instead.
  - description:"text" is the flag help and the description in generated docs.
  - env:"NAME" and flag:"name" rename this field's part of the env var or flag name. "-" skips that layer.
  - short:"p" is a pflag shorthand.
  - required:"true" makes Load fail if no layer sets the field.
  - secret:"true" hides the value in PrintConfig, errors, generated docs and flag help.
  - opaque:"true" decodes the field with its UnmarshalText method.
<!-- /docgen:doc -->

## name

`name:"key"` is the key in files, the base of the environment variable name and the base of the flag name. A nested field joins the names of its parents. With no `name`, the generator uses the `json` tag and then the `yaml` tag. An exported field with none of them is skipped, with a warning. Use kebab case, such as `listen-port`. See [Names of keys, variables and flags](../../concepts/naming.md).

## default

`default:"value"` is the value when no layer sets the field.

- The generator checks it against the field type, so a bad value fails `go generate`.
- A list default is split on the array separator, `,` unless `WithArraySeparator` changes it.
- On a type with its own `UnmarshalText` method, such as `netip.Addr`, the default is parsed when the config loads, and a bad value is a `ParseError` from `default tag`.
- An empty `default:""` is an error. Leave the tag off.
- A struct field cannot have a default.

## description

`description:"text"` is the flag help and the description column of the generated table and the comment in the sample config. Put the useful prose here, so the help, the table and the sample agree.

## env

`env:"NAME"` replaces this field's part of the environment variable name. `env:"-"` leaves the field out of the environment layer. The prefix and separator still apply to the rest of the name.

## flag

`flag:"name"` replaces this field's part of the flag name. `flag:"-"` leaves the field out of the flags.

## short

`short:"p"` gives the field a one-letter flag. It works with the pflag adapter only, since the standard library `flag` package has no shorthands. `-h` and the shorthand of the config file flag, `-c` by default, are rejected, and so are duplicates.

## required

`required:"true"` makes `Load` return a `RequiredError` when no layer sets the field. A required struct counts as set when any field in it is. Inside an optional struct, or a list or map element, the field is checked only when the struct or element exists. See [Require a setting](../../guides/required-settings.md).

## secret

`secret:"true"` redacts the value in `PrintConfig()` and in error messages, and leaves its default out of generated docs, sample configs and flag help. See [Mark secrets](../../guides/secrets.md).

## opaque

`opaque:"true"` decodes a named scalar type with its `UnmarshalText` method, in place of decoding it as a number or a string. See [Use your own types](../../guides/custom-types.md).

## Rules the generator enforces

- Sibling fields whose names collide are an error.
- A top-level field named `config` collides with the config file flag.
- A collection, which is a map or a list of structs, cannot have an `env` or `flag` tag.
