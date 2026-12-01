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

<!-- docgen:include repo=rust file=docs/concepts/spec.md section=Rust level=2 -->
## Rust

### The corpus runner

`configulator-rs` runs the shared conformance corpus from `configulator/tests/corpus.rs`. The test finds the spec directory in `CONFIGULATOR_SPEC_DIR`, runs every directory under `cases/`, and fails on a case that does not pass. A case named in `skip-rust.txt` is skipped, and that file is empty for this release. If `CONFIGULATOR_SPEC_DIR` is not set and no sibling checkout exists, the test prints `SKIP` and passes, so set the variable when you want the corpus to run. When the variable is set, a missing or empty `cases/` directory fails the test.

CI checks out the Go repository at a pinned commit, so a change to the spec on the Go default branch never breaks Rust CI by itself:

```yaml
- name: Checkout configulator (SPEC owner)
  uses: actions/checkout@d23441a48e516b6c34aea4fa41551a30e30af803 # v6.1.0
  with:
    repository: USA-RedDragon/configulator
    ref: ee63c5d2ef638250e59b541c7716a6ed6fd5eecb
    path: spec-repo
```

It then fails unless `spec/SPEC_VERSION` of that checkout equals the version that the workflow pins:

```yaml
EXPECTED_SPEC_VERSION: 0.4.2
```

A change to the spec moves the commit and the version together, once the corpus job passes. To run the corpus on your machine, check out the Go repository at that commit and point the variable at its `spec` directory:

```yaml
- name: Run corpus
  run: |
    CONFIGULATOR_SPEC_DIR="$PWD/spec-repo/spec" \
      cargo test --features testing --test corpus -- --nocapture
```

### Where Rust differs

The spec records these as divergences of the language and its libraries. They are not bugs:

- **A failed load returns no partial config.** The result is `Result<C, ConfigulatorError>`, so an error carries no config. The spec rule is that a failing layer contributes nothing, and Rust has no way to return the layers that did load.
- **One `FileLoader` reads every path.** Go picks a decoder by file extension. Rust uses the loader you pass to `FileOptions::new`, for `config.yaml` and `config.json` alike. To accept two formats, write a loader that picks by content or by path.
- **Negative durations are rejected.** `configulator::Duration` is unsigned, so `-1h` is a parse error.
- **A list flag repeats and does not split commas.** `--admins alice --admins bob` gives two elements. `--admins alice,bob` gives one element, `alice,bob`. Lists from the environment and from defaults still split on the array separator.
- **File keys are case sensitive,** and unknown keys are an error with the full path of the key, because the derive sets `deny_unknown_fields` on the shadow. `#[configulator(allow_unknown_fields)]` turns that off.

### Related pages

- [Derive attributes](../reference/rust/attributes.md)
- [Builder methods](../reference/rust/builder.md)
- [Errors](../reference/rust/errors.md)
<!-- /docgen:include -->
