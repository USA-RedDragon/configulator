# See where a value came from (Report)

Find out which layer set each field: a default, the config file, an environment variable or a flag. After the load, the report maps every field that has a value to its layer and a detail such as the file name, the variable name or the flag. Use it for a `--debug-config` command, for support requests, and for tests.

## What the report holds

Each entry has a path, a layer and a detail. The layer is one of `default`, `file`, `env` and `cli`. The detail depends on the layer:

- For a default, it is `default tag`.
- For a file, it is the path of the file.
- For the environment, it is the variable name.
- For a flag, it is `--name`.

The report records origins, never values, so a secret cannot leak through it. A field that has no default and that no layer set has no entry, so test for the presence of an entry instead of assuming one exists.

A higher layer replaces the same setting from a lower one, and the report shows the layer that won. See [Layers and precedence](../concepts/layers.md).

## Path grammar

A path is the declared names joined by `.`. A list element adds `[i]` with its index. A map key is the name itself unless it contains `.` or `[`, and then it is in double quotes. Inside the quotes a backslash and a double quote are escaped with a backslash. Examples:

- `http.port` is a field of a nested struct.
- `peers[1].slots` is a field of the second list element.
- `pools.web.size` is a field of a map value.
- `pools."eu.west".size` is a map value whose key contains a dot.

Recording is per element. When the file leaves out a field of a list element and a default fills it in, that element's entry is `default` with the detail `element default`, and a sibling element that the file set is `file`. A list or map itself has an entry for the layer that set it, and so do its elements. A list set by a higher layer replaces the whole list from a lower one, and the report shows the layer that wrote the list.

## The file that was loaded

The report also says which file was read. The path is the file that was read, or empty if none was. Go also reports how the path was chosen and which paths were searched, as the Go section shows.

## Why it works this way

The generated code records an origin each time a layer writes a field. The program never does it itself. The recording happens during the load, so there is no second pass over the struct. A layer that fails part-way records nothing, in line with the rule that a failed layer contributes no values.

## Pitfalls

**Expecting an entry for every field.** A field with no default and no value from any layer has no entry.

**Building a path by hand for a map key.** A key with a dot or a bracket needs the quotes. Use the paths that the report lists when in doubt.

## Related

- [Layers and precedence](../concepts/layers.md) describes the order of the layers.
- [Load a config file](load-a-config-file.md) shows the file layer and `--config`.
- [Validate a config](validate.md) checks the merged result.
- [Spec](../concepts/spec.md) holds the origin reporting rule.

## Go

### 1. The config

The struct has scalars, a list of structs and a map of structs, so the report shows the path forms for each:

<!-- docgen:code file=v2/examples/guides/report/main.go symbol=Config -->
```go
type Config struct {
	LogLevel string          `name:"log-level" default:"info" description:"log level"`
	HTTP     HTTP            `name:"http"`
	Token    string          `name:"token" secret:"true" description:"API token"`
	Hosts    []string        `name:"hosts" description:"allowed hosts"`
	Peers    []Peer          `name:"peers" description:"upstream peers"`
	Pools    map[string]Pool `name:"pools" description:"worker pools"`
}
```
<!-- /docgen:code -->

<!-- docgen:code file=v2/examples/guides/report/main.go symbol=Peer -->
```go
type Peer struct {
	Name  string `name:"name" description:"peer name"`
	Slots int    `name:"slots" default:"2" description:"connection slots"`
}
```
<!-- /docgen:code -->

<!-- docgen:code file=v2/examples/guides/report/main.go symbol=Pool -->
```go
type Pool struct {
	Size int `name:"size" default:"5" description:"worker count"`
}
```
<!-- /docgen:code -->

The file sets some of the values. `peers[0]` omits `slots`, and the map entry `eu.west` is empty:

<!-- docgen:code file=v2/examples/guides/report/config.yaml -->
```yaml
log-level: debug
hosts:
  - example.com
  - alice.example.com
http:
  port: 9090
peers:
  - name: bob
  - name: carol
    slots: 4
pools:
  web:
    size: 8
  "eu.west":
    {}
```
<!-- /docgen:code -->

### 2. Read the report

`c.Report()` returns a `*Report`. `Paths()` lists every recorded path in sorted order, and `Origin(path)` returns the `Origin` of one path and whether it has one:

<!-- docgen:code file=v2/examples/guides/report/main.go region=run -->
```go
func run(args []string, getenv configulator.Getenv, readFile func(string) ([]byte, error), out io.Writer) error {
	fs := pflag.NewFlagSet("myapp", pflag.ContinueOnError)
	c := configulator.New(ConfigSchema()).
		WithEnvironmentVariables(&configulator.EnvironmentVariableOptions{Prefix: "MYAPP_"}).
		WithFile(&configulator.FileOptions{
			Search:   []string{"config.yaml"},
			Decoders: configulator.Decoders{".yaml": yaml.Unmarshal},
		}).
		WithEnviron(getenv).
		WithReadFile(readFile)
	cpflag.Bind(c, fs, ConfigPFlagHooks(), nil)
	if err := fs.Parse(args); err != nil {
		return err
	}
	if _, err := c.Load(); err != nil {
		return err
	}

	rep := c.Report()
	for _, path := range rep.Paths() {
		o, _ := rep.Origin(path)
		fmt.Fprintf(out, "%-22s %-8s %s\n", path, o.Layer, o.Detail)
	}
	if _, ok := rep.Origin("token"); !ok {
		fmt.Fprintln(out, "token has no origin")
	}

	f := rep.File()
	fmt.Fprintf(out, "file: path=%q how=%s searched=%v\n", f.Path, pathOrigin(f.Origin), f.Searched)
	return nil
}
```
<!-- /docgen:code -->

<!-- docgen:output exec="cd v2/examples/guides/report && go run ." -->
```text
hosts                  file     config.yaml
http.host              default  default tag
http.port              file     config.yaml
log-level              file     config.yaml
peers                  file     config.yaml
peers[0].name          file     config.yaml
peers[0].slots         default  element default
peers[1].name          file     config.yaml
peers[1].slots         file     config.yaml
pools                  file     config.yaml
pools."eu.west".size   default  element default
pools.web.size         file     config.yaml
token has no origin
file: path="config.yaml" how=search searched=[config.yaml]
```
<!-- /docgen:output -->

The `token` field has no default, and no layer set it, so it has no entry. `Origin` returns `false` for it. Test with the second return value, as the program does.

### 3. Every layer at once

An environment variable replaces the file, and a flag replaces both. This run sets `MYAPP_HTTP_PORT` and `MYAPP_TOKEN`, and passes `--http.host`:

<!-- docgen:output exec="cd v2/examples/guides/report && MYAPP_HTTP_PORT=9001 MYAPP_TOKEN=abc123 go run . --http.host 0.0.0.0" -->
```text
hosts                  file     config.yaml
http.host              cli      --http.host
http.port              env      MYAPP_HTTP_PORT
log-level              file     config.yaml
peers                  file     config.yaml
peers[0].name          file     config.yaml
peers[0].slots         default  element default
peers[1].name          file     config.yaml
peers[1].slots         file     config.yaml
pools                  file     config.yaml
pools."eu.west".size   default  element default
pools.web.size         file     config.yaml
token                  env      MYAPP_TOKEN
file: path="config.yaml" how=search searched=[config.yaml]
```
<!-- /docgen:output -->

### 4. The file that was loaded

`rep.File()` returns a `FileResult`:

- `Path` is the file that was read, or an empty string if none was.
- `Origin` is `PathSearch` when a search path matched, `PathConfigFlag` when the operator passed `--config`, `PathExplicit` when `FileOptions.Explicit` was set, and `PathNone` when no file was loaded.
- `Searched` lists the configured search paths.

The last line of the output above shows a search match. With `-c`:

<!-- docgen:output exec="scripts/docs-run.sh -t 1 v2/examples/guides/report go run . -c config.yaml" -->
```text
file: path="config.yaml" how=config flag searched=[config.yaml]
```
<!-- /docgen:output -->

The generated code calls a `SetOrigin` function each time a layer writes a field. The program never calls it.

### Go pitfalls

**Calling Report before Load.** A report requested before the load is empty, not an error. `Paths()` returns no paths and `Origin` returns `false` for every path.

See [Package configulator](../reference/go/configulator.md) for `Report`, `Origin`, `Layer` and `FileResult`.

<!-- docgen:include repo=rust file=docs/guides/report.md section=Rust level=2 -->
## Rust

### 1. The config

The config has a default, a nested struct, a secret, a list of scalars, a list of structs and a map of structs:

```rust
#[derive(Config, Debug)]
pub struct ReportApp {
    #[configulator(name = "log-level", default = "info", description = "log level")]
    pub log_level: String,

    #[configulator(name = "http", nested)]
    pub http: ReportHttp,

    #[configulator(name = "token", secret, description = "API token")]
    pub token: String,

    #[configulator(name = "hosts", description = "allowed hosts")]
    pub hosts: Vec<String>,

    #[configulator(name = "peers", nested)]
    pub peers: Vec<ReportPeer>,

    #[configulator(name = "pools", nested)]
    pub pools: BTreeMap<String, ReportPool>,
}
```

```rust
#[derive(Config, Debug)]
pub struct ReportPeer {
    #[configulator(name = "name", description = "peer name")]
    pub name: String,

    #[configulator(name = "slots", default = "2", description = "connection slots")]
    pub slots: u32,
}
```

```rust
#[derive(Config, Debug)]
pub struct ReportPool {
    #[configulator(name = "size", default = "5", description = "worker count")]
    pub size: u32,
}
```

The file sets some fields and leaves others to defaults. One map key has a dot:

```yaml
log-level: debug
hosts:
  - example.com
  - alice.example.com
http:
  port: 9090
peers:
  - name: bob
  - name: carol
    slots: 4
pools:
  web:
    size: 8
  "eu.west": {}
```

### 2. Read the report

`load_with_report()` returns the config and a `Report`. `report.paths()` lists every path with an entry. `report.origin(path)` returns `Option<Origin>`, where `Origin` has a `layer` and a `detail`. `Layer` implements `Display`, and prints `default`, `file`, `env` or `cli`:

```rust
let (_config, report) = Configulator::<ReportApp>::new()
    .with_file(FileOptions {
        explicit: Some("docs-examples/data/report-app.yaml".into()),
        ..FileOptions::new(serde_loader(|s| serde_yaml_ng::from_str(s)))
    })
    .with_environment_variables(EnvironmentVariableOptions {
        prefix: "MYAPP_".into(),
        separator: "_".into(),
    })
    .with_cli_flags(CLIFlagOptions {
        separator: ".".into(),
    })
    .with_env_vars(env)
    .with_cli_args(args)
    .load_with_report()
    .expect("the config loads");
for path in report.paths() {
    if let Some(origin) = report.origin(path) {
        println!(
            "{path:<22} {:<8} {}",
            origin.layer.to_string(),
            origin.detail
        );
    }
}
if report.origin("token").is_none() {
    println!("token has no origin");
}
println!("file: {:?}", report.file());
```

```text
hosts                  file     docs-examples/data/report-app.yaml
http.host              default  default tag
http.port              file     docs-examples/data/report-app.yaml
log-level              file     docs-examples/data/report-app.yaml
peers                  file     docs-examples/data/report-app.yaml
peers[0].name          file     docs-examples/data/report-app.yaml
peers[0].slots         default  element default
peers[1].name          file     docs-examples/data/report-app.yaml
peers[1].slots         file     docs-examples/data/report-app.yaml
pools                  file     docs-examples/data/report-app.yaml
pools."eu.west".size   default  element default
pools.web.size         file     docs-examples/data/report-app.yaml
token has no origin
file: Some("docs-examples/data/report-app.yaml")
```

- `http.host` is a default, and its detail is `default tag`.
- `peers[0].slots` and `pools."eu.west".size` are defaults that filled an element the file left out. Their detail is `element default`.
- `peers` and `pools` have an entry for the layer that set the collection, and each element has its own entries.
- The map key `eu.west` contains a dot, so its path quotes it. `web` does not need quotes.
- `token` has no default and no layer set it, so it has no entry and `origin` returns `None`.

### 3. Every layer at once

An environment variable, a flag and a file now set values. The flag wins over the file, and the environment variable wins over a default:

```text
hosts                  file     docs-examples/data/report-app.yaml
http.host              cli      --http.host
http.port              env      MYAPP_HTTP_PORT
log-level              file     docs-examples/data/report-app.yaml
peers                  file     docs-examples/data/report-app.yaml
peers[0].name          file     docs-examples/data/report-app.yaml
peers[0].slots         default  element default
peers[1].name          file     docs-examples/data/report-app.yaml
peers[1].slots         file     docs-examples/data/report-app.yaml
pools                  file     docs-examples/data/report-app.yaml
pools."eu.west".size   default  element default
pools.web.size         file     docs-examples/data/report-app.yaml
token                  env      MYAPP_TOKEN
file: Some("docs-examples/data/report-app.yaml")
```

`http.host` is `cli` with the detail `--http.host`. `http.port` is `env` with the variable name. `token` now has an entry, and the report shows its layer and never its value.

### 4. The file that was loaded

`report.file()` returns `Option<PathBuf>`: the file that was read, or `None` when no file was read. The last line of each output above shows it. Rust has no origin kind for the file and no list of searched paths. Rust also has no report before a load: the report exists only as the second value of `load_with_report()`.

### Rust pitfalls

**Expecting an entry for every field.** `token` has no entry in the first run. Test `origin(path).is_some()` before you unwrap it.

**Building a path by hand for a map key.** A key with a `.` or a `[` is quoted, as in `pools."eu.west".size`. Iterate `report.paths()` when unsure.

### Related

- [Builder methods](../reference/rust/builder.md) for `load_with_report`, `Origin` and `Layer`.
- [Errors](../reference/rust/errors.md) for the errors that the load returns.
- [Validate a config](https://github.com/USA-RedDragon/configulator-rs/blob/16bfa9d0a2185e20563a9b0562b45a9500d67bb4/docs/guides/validate.md) checks the merged result.
<!-- /docgen:include -->
