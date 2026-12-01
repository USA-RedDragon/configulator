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
