# Error types

`Load` returns these error types, which `errors.As` matches. An error from your `Validate` method is returned as it is.

<!-- docgen:doc pkg=. section="Errors" -->
Load returns these error types, which errors.As can match: ParseError, DecodeError, UnknownKeyError, OpaqueSpellingError, MissingFileError, SearchPathError, NoFileFoundError, RequiredError, BadEnvOptionsError and FlagConflictError. An error from Validate is returned as it is. A bad value in a JSON file is a ParseError inside the DecodeError, with the full dotted path of the field.
<!-- /docgen:doc -->

## ParseError

<!-- docgen:doc pkg=. name=ParseError -->
ParseError reports a value that could not be parsed into its field.
<!-- /docgen:doc -->

## DecodeError

<!-- docgen:doc pkg=. name=DecodeError -->
DecodeError wraps an error from the Unmarshal function for a config file. When the generated JSON decoding finds a bad value or an unknown key, Err is a \*ParseError with the file as its Source, or an \*UnknownKeyError.
<!-- /docgen:doc -->

## UnknownKeyError

<!-- docgen:doc pkg=. name=UnknownKeyError -->
UnknownKeyError reports a key in a JSON config file that matches no field, from a decoder that rejects unknown members, like StrictJSON. It comes wrapped in a DecodeError.
<!-- /docgen:doc -->

## OpaqueSpellingError

<!-- docgen:doc pkg=. name=OpaqueSpellingError -->
OpaqueSpellingError reports a config file that wrote a text value (like a CIDR or duration) as a nested table/mapping instead of a string.
<!-- /docgen:doc -->

## MissingFileError

<!-- docgen:doc pkg=. name=MissingFileError -->
MissingFileError reports that a config file named by --config or FileOptions.Explicit could not be read. It is returned regardless of FileOptions.RequireFound, and the search paths are not tried instead.
<!-- /docgen:doc -->

## SearchPathError

<!-- docgen:doc pkg=. name=SearchPathError -->
SearchPathError reports a search path that exists but can't be read, such as a directory. A search path that doesn't exist is just skipped.
<!-- /docgen:doc -->

## NoFileFoundError

<!-- docgen:doc pkg=. name=NoFileFoundError -->
NoFileFoundError reports that RequireFound was set and no search path matched.
<!-- /docgen:doc -->

## RequiredError

<!-- docgen:doc pkg=. name=RequiredError -->
RequiredError reports a field tagged required:"true" that no layer set.
<!-- /docgen:doc -->

## BadEnvOptionsError

<!-- docgen:doc pkg=. name=BadEnvOptionsError -->
BadEnvOptionsError is returned by Load when EnvironmentVariableOptions has a prefix that isn't uppercase or a separator containing "-". Env names built from either could never match.
<!-- /docgen:doc -->

## FlagConflictError

<!-- docgen:doc pkg=. name=FlagConflictError -->
FlagConflictError is returned by Load when a flag adapter's Bind could not add a flag because its name or shorthand is already taken, by a flag already on the FlagSet or by another config field. pflag and flag panic on a duplicate, so Bind returns this through Load instead.
<!-- /docgen:doc -->

The flag packages name this error in their hooks:

<!-- docgen:errors pkg=flags/pflag type=Hooks -->
The doc comments of [`Hooks`](https://pkg.go.dev/github.com/USA-RedDragon/configulator/v2/flags/pflag#Hooks) and its methods name no error.
<!-- /docgen:errors -->

For each error with its real message, see [Fix problems](../../troubleshooting.md) and [Handle load errors](../../guides/load-errors.md).
