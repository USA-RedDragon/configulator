# Check docs in CI and pre-commit

Generated docs are only useful while they are current. The generator has a check mode that changes nothing and fails when a README table or sample file differs from what the struct would produce, so CI and pre-commit can stop a change that edits the config and forgets the docs. This guide builds on [Generate docs and a sample config](generate-docs.md).

## Why stale docs fail CI

The check builds the new content in memory and compares it byte for byte with the file. The comparison is exact, so a table edited by hand, a changed description or a reordered field is stale even when the difference is only whitespace. A stale file fails the check with a message that names the file and the command that fixes it, and nothing is written. A current file prints nothing and passes.

## Exit codes

- **0:** every checked file is current.
- **1:** a file is stale, or the generator failed. The message says which.
- **2:** bad usage, such as asking for a check with no file to check.

A script can tell bad usage from the other failures by the status.

## Pre-commit

A pre-commit hook runs the generator when a commit touches the config source or the docs. Without the check mode, the hook writes the files, and pre-commit then fails the commit because files changed. Stage the changes and commit again. With the check mode, the hook fails without writing. Pass the same flags to the hook as to the generation step, or the check reports a stale README that the generator would not change.

## CI

The simplest CI check is a step that runs the generator in check mode on the README and on the sample file. The job needs a checkout and the toolchain that runs the generator. A reusable workflow can do the check and the fix: it fails pull requests from forks when the README or example config is stale, and on pushes to the default branch and on pull requests from branches in the same repository, such as a dependency bot's, it commits the update. It generates in a read-only job and commits from a separate job that runs no repository code, using a GitHub App token.

## Pitfalls

- **Commit the generated files.** The check compares the working tree, so uncommitted output passes locally and fails in CI.
- **Match the flags.** A check with a different prefix or separator than the generation step reports a stale README that the generator would not change.
- **Forks cannot push.** The reusable workflow fails a fork's pull request rather than committing to it, so a contributor regenerates and commits the result.

## Go

### Run -check by hand

`-check` works with `-markdown-file` and `-sample-file`. The same command that writes the file checks it when `-check` is added. The script `check-stale.sh` copies the two generated files into a `stale` directory, changes the default port in each copy and checks them, then checks the real files:

<!-- docgen:code file=v2/examples/guides/gendocs/check-stale.sh -->
```sh
#!/bin/sh
# Make stale copies of the generated files, then run each -check against them.
cd "$(dirname "$0")" || exit 1
mkdir stale
trap 'rm -rf stale' EXIT
cp README.md config.example.yaml stale
sed -i 's/`8080`/`9090`/' stale/README.md
sed -i 's/port: 8080/port: 9090/' stale/config.example.yaml

go tool configulator -type Config -markdown -markdown-file stale/README.md -env-prefix MYAPP_ -check
echo "exit status $?"
go tool configulator -type Config -sample -sample-file stale/config.example.yaml -check
echo "exit status $?"
go tool configulator -type Config -sample -sample-file config.example.yaml -check
echo "exit status $?"
```
<!-- /docgen:code -->

Running it shows the message and the exit status of each check:

<!-- docgen:output exec="sh v2/examples/guides/gendocs/check-stale.sh 2>&1" -->
```text
configulator: stale/README.md is out of date; run go tool configulator -type Config -markdown -markdown-file stale/README.md -env-prefix MYAPP_
exit status 1
configulator: stale/config.example.yaml is out of date; run go tool configulator -type Config -sample -sample-file stale/config.example.yaml
exit status 1
exit status 0
```
<!-- /docgen:output -->

`-check` with no file to check is rejected with status 2:

<!-- docgen:output exec="cd v2/examples/guides/gendocs && go tool configulator -type Config -markdown -check 2>&1; echo \"exit status $?\"" -->
```text
configulator: -check needs -markdown-file or -sample-file
exit status 2
```
<!-- /docgen:output -->

### Add pre-commit hooks

The repository ships three hooks in `.pre-commit-hooks.yaml`. Each runs `go tool configulator`, so it uses the version in your `go.mod`, and each takes the generator flags from `args:`:

<!-- docgen:code file=.pre-commit-hooks.yaml -->
```yaml
# Both hooks run the configulator version pinned by the repository's own
# go.mod (go get -tool github.com/USA-RedDragon/configulator/v2/cmd/configulator).
- id: configulator-markdown
  name: configulator markdown
  description: Render the config reference table into a Markdown file between configulator markers.
  entry: go tool configulator -markdown
  language: system
  pass_filenames: false
  files: '\.(go|md)$'
- id: configulator-generate
  name: configulator generate
  description: Regenerate the *_configulator.go loader.
  entry: go tool configulator
  language: system
  pass_filenames: false
  files: '\.go$'
- id: configulator-sample
  name: configulator sample
  description: Write a sample config file, such as config.example.yaml.
  entry: go tool configulator -sample
  language: system
  pass_filenames: false
  files: '\.(go|ya?ml)$'
```
<!-- /docgen:code -->

Add them to `.pre-commit-config.yaml` with the same flags as your `go:generate` lines:

```yaml
repos:
  - repo: https://github.com/USA-RedDragon/configulator
    rev: v2.6.0
    hooks:
      - id: configulator-generate
        args: [-dir, internal/config, -type, Config]
      - id: configulator-markdown
        args: [-dir, internal/config, -type, Config, -markdown-file, README.md, -env-prefix, MYAPP_]
      - id: configulator-sample
        args: [-dir, internal/config, -type, Config, -sample-file, config.example.yaml]
```

Add `-check` to an `args:` list to fail without writing. The hooks run only when a file matching their `files:` pattern changes.

### Check in GitHub Actions

The step reads the Go version from `go.mod` and runs the generator with `-check`:

```yaml
jobs:
  config-docs:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version-file: go.mod
      - run: go tool configulator -dir internal/config -type Config -markdown -markdown-file README.md -env-prefix MYAPP_ -check
      - run: go tool configulator -dir internal/config -type Config -sample -sample-file config.example.yaml -check
```

### Use the reusable workflow

The [configulator-docs reusable workflow](https://github.com/USA-RedDragon/reusable-actions#configulator-docs-workflow) runs `go tool configulator`, so it uses the version in your `go.mod`:

```yaml
jobs:
  config-docs:
    permissions:
      contents: read
    uses: USA-RedDragon/reusable-actions/.github/workflows/configulator-docs.yaml@v2
    with:
      dir: internal/config
      type: Config
      env-prefix: MYAPP_
      app-id: ${{ vars.AUTO_COMMIT_APP_ID }}
    secrets:
      app-key: ${{ secrets.AUTO_COMMIT_APP_KEY }}
```

### Go pitfalls

**The package must build.** The generator reads the program's types, so a package that does not build fails the check with a type error instead of a stale-file message.

### Related pages

- [Generate docs and a sample config](generate-docs.md)
- [The generator](../concepts/generator.md)
- [Command-line options](../reference/go/command-line.md)

<!-- docgen:include repo=rust file=docs/guides/check-docs-in-ci.md section=Rust level=2 -->
## Rust

### Run `--check` by hand

`--check` works with `--markdown-file` and `--sample-file`. Add it to the command that writes the file. It changes nothing, prints nothing for a current file, and exits 1 with the command that fixes a stale one. The copies in `docs-examples/gendocs/stale/` have `9090` where the struct has `8080`:

```text
configulator: docs-examples/gendocs/stale/README.md is out of date; run configulator --dir docs-examples --type GendocsConfig --markdown --markdown-file docs-examples/gendocs/stale/README.md --env-prefix MYAPP_
exit status 1
```

```text
configulator: docs-examples/gendocs/stale/config.example.yaml is out of date; run configulator --dir docs-examples --type GendocsConfig --sample --sample-file docs-examples/gendocs/stale/config.example.yaml
exit status 1
```

The real files are current:

```text
exit status 0
```

### Exit codes

- **0:** every checked file is current.
- **1:** a file is stale, or any other error, such as a type the command cannot find, a README with no markers, or a struct that the derive would reject.
- **2:** bad usage, such as `--check` with no file to check:

```text
configulator: --check needs --markdown-file or --sample-file
exit status 2
```

So a status of 1 does not always mean a stale file. Read the message. A struct that the derive rejects stops the command with the derive's reason, and the same struct would fail to compile:

```rust
use configulator::Config;

#[derive(Config)]
struct DuplicateShort {
    #[configulator(name = "listen", short = 'p')]
    listen: u16,

    #[configulator(name = "peer", short = 'p')]
    peer: u16,
}
```

```text
configulator: DuplicateShort.peer: short = 'p' is already used by field "listen"
exit status 1
```

The command also rejects flags that would clash when the program loads: two with one name or shorthand, or one that takes `--config`, `-c`, `--help` or `-h`.

### Add pre-commit hooks

The repository ships two hooks in `.pre-commit-hooks.yaml`:

```yaml
- id: configulator-markdown
  name: configulator markdown
  description: Render the config reference table into a Markdown file between configulator markers.
  entry: scripts/pre-commit-configulator.sh --markdown
  language: script
  pass_filenames: false
  files: '\.(rs|md)$'
- id: configulator-sample
  name: configulator sample
  description: Write a sample config file, such as config.example.yaml.
  entry: scripts/pre-commit-configulator.sh --sample
  language: script
  pass_filenames: false
  files: '\.(rs|ya?ml)$'
```

Each hook runs `scripts/pre-commit-configulator.sh`. It reads the `configulator-rs` version from `Cargo.lock`, installs that `configulator-cli` into `~/.cache/configulator-cli/<version>` the first time, and runs it with your `args`:

```sh
#!/usr/bin/env bash
set -euo pipefail

if [[ ! -f Cargo.lock ]]; then
  echo "configulator: no Cargo.lock in $PWD" >&2
  exit 1
fi
version=$(awk '/^name = "configulator-rs"$/ { found = 1; next } found && /^version = / { gsub(/"/, "", $3); print $3; exit }' Cargo.lock)
if [[ -z $version ]]; then
  echo "configulator: configulator-rs is not in Cargo.lock" >&2
  exit 1
fi

root=${XDG_CACHE_HOME:-$HOME/.cache}/configulator-cli/$version
if [[ ! -x $root/bin/configulator ]]; then
  cargo install --quiet --locked --root "$root" --version "=$version" configulator-cli
fi
exec "$root/bin/configulator" "$@"
```

Use the repository tag that matches the `configulator-rs` version in your `Cargo.lock` as `rev`, and pass the same flags as your generation step:

```text
repos:
  - repo: https://github.com/USA-RedDragon/configulator-rs
    rev: v0.5.1
    hooks:
      - id: configulator-sample
        args: [--type, AppConfig, --sample-file, config.example.yaml]
      - id: configulator-markdown
        args: [--type, AppConfig, --markdown-file, README.md, --env-prefix, MYAPP_]
```

Without `--check`, a hook that changes a file fails the commit. Stage the change and commit again. Add `--check` to an `args` list to fail without writing. The hooks run only when a `.rs`, `.md` or `.yaml` file changes.

### Check in GitHub Actions

A plain step needs a checkout, a Rust toolchain and the same version as `Cargo.lock`. This job reads the version from the lock file, installs the command and runs both checks:

```yaml
jobs:
  config-docs:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: dtolnay/rust-toolchain@stable
      - name: Install configulator-cli
        run: |
          version=$(awk '/^name = "configulator-rs"$/ { found = 1; next } found && /^version = / { gsub(/"/, "", $3); print $3; exit }' Cargo.lock)
          cargo install configulator-cli --locked --version "=${version}"
      - run: configulator --type AppConfig --markdown --markdown-file README.md --env-prefix MYAPP_ --check
      - run: configulator --type AppConfig --sample --sample-file config.example.yaml --check
```

### Use the reusable workflow

The [configulator-docs reusable workflow](https://github.com/USA-RedDragon/reusable-actions#configulator-docs-workflow) with `language: rust` installs the `configulator-cli` that matches `Cargo.lock`. It needs `configulator-rs` 0.2.2 or later. Pass the same prefix and separators as the program:

```yaml
jobs:
  config-docs:
    permissions:
      contents: read
    uses: USA-RedDragon/reusable-actions/.github/workflows/configulator-docs.yaml@v2
    with:
      language: rust
      type: AppConfig
      env-prefix: MYAPP_
      env-separator: _
      app-id: ${{ vars.AUTO_COMMIT_APP_ID }}
    secrets:
      app-key: ${{ secrets.AUTO_COMMIT_APP_KEY }}
```

It generates in a read-only job and commits from a second job that runs no repository code. The job that holds the app token does not run `cargo install`, tests or build scripts. The inputs `dir`, `file`, `sample-file`, `sample-format`, `flag-separator` and `working-directory` change where it looks and what it writes. `version` overrides the version from `Cargo.lock`.

### Rust pitfalls

**A command version that differs from `Cargo.lock`.** The command renders with the version it was built from. An older or newer one can print a different table or sample than the library the program links, so the check fails or passes for the wrong reason. Install `=<version>` from the lock file, as the hook script and the workflow do, and let Renovate bump both together.

**Prefix and separator flags that differ from the program.** The table shows the names you pass. A check without the program's `--env-prefix` reports a current file as stale:

```text
configulator: docs-examples/gendocs/README.md is out of date; run configulator --dir docs-examples --type GendocsConfig --markdown --markdown-file docs-examples/gendocs/README.md
exit status 1
```

**Commit the generated files.** The check compares the working tree, so output that is not committed passes locally and fails in CI.

**Forks cannot push.** The reusable workflow fails a fork's pull request instead of committing to it, so the contributor runs the command and commits the result.

### Related pages

- [Generate docs and a sample config](https://github.com/USA-RedDragon/configulator-rs/blob/16bfa9d0a2185e20563a9b0562b45a9500d67bb4/docs/guides/generate-docs.md)
- [The generator](https://github.com/USA-RedDragon/configulator-rs/blob/16bfa9d0a2185e20563a9b0562b45a9500d67bb4/docs/concepts/generator.md)
- [The configulator command](../reference/rust/command-line.md)
<!-- /docgen:include -->
