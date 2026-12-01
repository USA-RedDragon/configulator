# The shared spec

configulator behaves the same across implementations because they follow one written spec and pass the same conformance corpus. This page says what the spec covers and where implementations may differ.

## The spec

The spec is at [spec/SPEC.md](../../spec/SPEC.md). It governs two implementations, one in Go and [configulator-rs](https://github.com/USA-RedDragon/configulator-rs), and it has these parts:

- Terms: layer, shadow, presence, leaf, collection, composite, opaque leaf, explicit and search paths.
- Normative rules, which every implementation must meet: presence of a field decides which layer set it, the order of the layers, how nested structs merge, how explicit and search paths differ, optional fields, collections, the naming of environment variables, the `--config` flag, origin reporting, zero values and what a failed load returns.
- Capability tables, which record behavior that belongs to the decoder or the argument parser and may differ by language and by format.
- The conformance corpus in [spec/cases](../../spec/cases), a set of JSON cases that each implementation runs.

The version of the spec is in the file `spec/SPEC_VERSION`.
## What the spec fixes

These behave identically in every implementation:

- The order is defaults, file, environment, flags, and a higher layer replaces a lower value.
- A layer sets a field when the field is present in it. A value equal to a default or to zero is not treated as unset.
- Nested structs merge field by field. Lists and scalars replace.
- An explicit config path must exist, and a search path that is missing is skipped.
- A variable name is the prefix plus the upper-cased declared names joined by the separator, with `-` as `_` in tag-derived parts.
- An origin report maps dotted paths to a layer and a detail.

## What can differ

The capability tables record differences that come from the libraries underneath:

- How repeated flags and list separators on the command line work.
- Whether keys in a file are case sensitive, and whether unknown keys are rejected. These belong to the file decoder.
- Which decoder reads a path: Go picks one by file extension.
- Whether negative durations are allowed.

## Why it matters

A team that runs services in two languages can give them the same file, the same variable names and the same flags, and expect the same result. A change that touches a normative rule starts with the spec and its corpus, and then changes each implementation. See [Layers and precedence](layers.md) and [Versioning and compatibility](../project/versioning.md).

## Go

The Go module <!-- docgen:gomod field=module file=v2/go.mod -->`github.com/USA-RedDragon/configulator/v2`<!-- /docgen:gomod --> implements the spec, and its tests run the conformance corpus. The version of the spec is the content of `spec/SPEC_VERSION`:

<!-- docgen:code file=spec/SPEC_VERSION -->
```
0.4.1
```
<!-- /docgen:code -->
