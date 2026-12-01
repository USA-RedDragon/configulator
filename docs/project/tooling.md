# Tooling and checks

How to build, test and regenerate the parts of this repository, and how the docs are checked.

## Layout

| Path | What |
|---|---|
| `v2/` | The v2 module: library, generator, flag packages and decoders |
| `v2/cmd/configulator/` | The generator |
| `v2/impl/` | Helpers for generated code. Not a public API |
| `v2/examples/` | Runnable examples, each a module of its own, listed in `go.work` |
| `v2/internal/exampleconfig/` | The config type that the doc examples use |
| `spec/` | The shared spec and its conformance corpus |
| `docs/` | The pages of this site |
| `.docgen.yaml` | The settings of docgen for the pages |

## Tests

From the `v2` directory:

```sh
go vet ./...
go test -race -count=1 ./...
```

Each directory under `v2/examples/` is its own module. Build and test it from its directory, with the workspace of the repository root so that it uses the local library:

```sh
cd v2/examples/guides
go generate ./...
go vet ./...
go test ./...
```

`go generate` rewrites each `config_configulator.go`, so run it after a change to the generator and look at the diff.

## Docs

Facts on these pages come from the code through [docgen](https://github.com/USA-RedDragon/docgen), version <!-- docgen:var name=docgen code=false -->v0.1.0<!-- /docgen:var -->. A marker is a pair of comments, and docgen writes the text between them. Never edit that text by hand. Change the code or the marker, then run:

```text
go run github.com/USA-RedDragon/docgen@v0.1.0 update
```

To see what is stale without writing:

```text
go run github.com/USA-RedDragon/docgen@v0.1.0 check -diff
```

`check` exits 1 when a page is stale, a region is unused or a link is broken. The docs workflow runs it on every pull request and on every push to the main branch.

Pages that run programs need the workspace. With `GOWORK` pointing at the `go.work` of the repository root, the examples build against the local library.

## Build the site

The site is built with pandoc, from the Markdown pages and the scripts in `docs/site/`. The build script prints the path of the home page:

```sh
docs/site/install-pandoc.sh "$HOME/.cache/pandoc"
PATH="$HOME/.cache/pandoc/pandoc-3.13/bin:$PATH" docs/site/build.sh
python3 docs/site/check-links.py artifacts/docs-site
```

The output is in `artifacts/docs-site`. `build.sh --versions` also builds a tree for each release tag that has `docs/nav.md`, and the version menu of the site lists them.

## Generated files

`config_configulator.go` files are generated and have a `Code generated` header. Linters skip them, and a pull request changes them only through `go generate`.

## Logo

The master files of the logo are in `docs/brand/`: `configulator.svg`, the mark that the site header shows, colored by `currentColor`, and `icon.svg`, which the build copies to `favicon.svg`. Make other sizes from these files and do not redraw them.
