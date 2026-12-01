# Site outline

This page lists the pages of the docs site in reading order, by section; the site builds its navigation from it.

- [Overview](../README.md)
- Get started
  - [Install](start/01-install.md)
  - [Your first config](start/02-first-config.md)
  - [Generated docs](start/03-generated-docs.md)
- Guides
  - [Load a config file](guides/load-a-config-file.md)
  - [Use JSON, YAML or TOML files](guides/file-formats.md)
  - [Read environment variables](guides/environment-variables.md)
  - [Use command-line flags](guides/command-line-flags.md)
  - [Use subcommands](guides/subcommands.md)
  - [Mark secrets](guides/secrets.md)
  - [Require a setting](guides/required-settings.md)
  - [Validate a config](guides/validate.md)
  - [Use your own types](guides/custom-types.md)
  - [See where a value came from](guides/report.md)
  - [Handle load errors](guides/load-errors.md)
  - [Generate docs and a sample config](guides/generate-docs.md)
  - [Check docs in CI and pre-commit](guides/check-docs-in-ci.md)
  - [Test code that loads config](guides/test-config-loading.md)
  - [Migrate from another config loader](guides/migrate.md)
- Concepts
  - [Layers and precedence](concepts/layers.md)
  - [Names of keys, variables and flags](concepts/naming.md)
  - [How the generator works](concepts/generator.md)
  - [Types](concepts/types.md)
  - [The shared spec](concepts/spec.md)
- Go reference
  - [Package configulator](reference/go/configulator.md)
  - [Package flags/pflag](reference/go/pflag.md)
  - [Package flags/std](reference/go/std.md)
  - [Package decoders/jsonv2](reference/go/jsonv2.md)
  - [Struct tags](reference/go/struct-tags.md)
  - [The configulator command](reference/go/command-line.md)
  - [Options](reference/go/options.md)
  - [Supported types](reference/go/types.md)
  - [Generated Markdown table](reference/go/markdown-table.md)
  - [Error types](reference/go/errors.md)
- Rust reference
  - [Derive attributes](reference/rust/attributes.md)
  - [Builder methods](reference/rust/builder.md)
  - [Supported types](reference/rust/types.md)
  - [Errors](reference/rust/errors.md)
  - [The configulator command](reference/rust/command-line.md)
- Help and project
  - [Fix problems](troubleshooting.md)
  - [Tooling and checks](project/tooling.md)
  - [Versioning and compatibility](project/versioning.md)
  - [License](project/license.md)

Each item is a link to a page, or, for a page that is planned and not written, its title and its path in code. A link to a file that is not a page, or to another site, shows in the navigation and opens that file or site. A link to a page outside `docs/`, such as `../README.md`, builds that file as a page of the site.
