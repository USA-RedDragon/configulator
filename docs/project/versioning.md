# Versioning and compatibility

What a release changes, what stays stable, and how the Go module and the spec are versioned.

## Modules

- `github.com/USA-RedDragon/configulator/v2` is the current module, in the `v2` directory. Its releases are tags of the form `v2.MINOR.PATCH`, and the latest release is <!-- docgen:var name=configulator code=false -->v2.6.4<!-- /docgen:var -->.
- `github.com/USA-RedDragon/configulator`, at the root, is v1. It uses reflection and gets bug fixes only.

## The public surface

The API of the packages `configulator`, `flags/pflag`, `flags/std` and `decoders/jsonv2`, the generator flags, the struct tags, and the names that configulator builds for keys, environment variables and flags. The `impl` package is for generated code only. Do not import it from your own code.

## Generated code and the library

The generated file and the library are meant to match. Use `go get -tool` so the generator version comes from your `go.mod`, and run `go generate` again after you change the version.

## Changes that affect behavior

A release can change a default. In v2.4.0 the default environment separator went from `__` to `_`, so a name such as `MYAPP_HTTP__PORT` became `MYAPP_HTTP_PORT`. Set `Separator` explicitly in `EnvironmentVariableOptions` and the names stay the same across upgrades. A program that migrates should copy whatever its old code produced.

Read the release notes of each version before you upgrade: <https://github.com/USA-RedDragon/configulator/releases>. Pin the version in `go.mod` and in pre-commit and CI configuration, so that an upgrade is a change that you review.

## The Go version

The minimum Go version is <!-- docgen:gomod field=go file=v2/go.mod -->`1.27`<!-- /docgen:gomod -->.

## The spec

Both implementations follow `spec/SPEC.md`. Its version is in `spec/SPEC_VERSION`, and the conformance corpus is in `spec/cases`. See [The shared spec](../concepts/spec.md).
