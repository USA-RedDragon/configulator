# Types

The generator accepts a fixed set of field types and writes loading code for each. This page explains how the types are grouped.

## Leaves, composites and collections

- A leaf is a field decoded from a single scalar value: a string, a number, a boolean, a duration, an address, a path. Every layer can set a leaf.
- A composite is a nested struct. It has no value of its own. Its fields are leaves, composites or collections, and their names join with the name of the struct.
- A collection is a map or a list of structs. A file can set a collection, and the environment layer and the flags cannot. The generator skips a collection for those layers and prints a warning, and an environment or flag name on a collection is an error.

## Optional fields

An optional field stays unset until a layer sets it, so a program can tell unset from zero. An optional struct is allocated when a layer sets one of its fields, and a required field inside it is checked only when the struct exists. See [Require a setting](../guides/required-settings.md).

## Lists

A list of scalars loads from a file as a list, and from the environment and from defaults as a comma separated string. The separator of the environment and the defaults is configurable. A list from a higher layer replaces the lower list. It never appends. How a flag takes a list depends on the flag parser: see the capability table of the [spec](spec.md).

## Types that parse text

A type that can parse itself from text can be a leaf, such as an IP address, and so can types of your own. The generator cannot run that parsing code, so it parses such a default when the config loads. A named scalar type that parses from text is read as a plain scalar unless the field is marked opaque. See [Use your own types](../guides/custom-types.md).

## Go

In Go, an optional field is a pointer: `*string`, `*time.Duration` and `*Listener` all work. A type that parses text has an `UnmarshalText` method, such as `netip.Addr` or `net.IP`. `opaque:"true"` makes a named scalar such as `type Level int` use `UnmarshalText`. Lists on the pflag adapter split on commas and can be repeated. Generic config types are a generator error. The table of every type is in [Supported types](../reference/go/types.md).
