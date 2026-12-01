# Use JSON, YAML or TOML files

Load the config from a JSON, YAML or TOML file. The program is set up with the decoders it accepts. Depending on the language, the decoder or the config type decides how strict the file is about unknown keys and about the case of keys.

## What every format shares

Whatever the format, the file layer behaves the same way:

- The file is decoded into a copy of the config in which every field can tell set from unset. A key that is present with a zero value still replaces the default, and a key that is absent leaves it alone. A `null` value counts as absent.
- Scalar types are strict, as in JSON. A number for a string field, a string for a number or bool field, and a fraction for an integer field are errors. An integer for a float field is fine.
- A duration is written as a string such as `"45s"`, and a port is a number.
- An error about a bad value or an unknown key names the full dotted path of the value or key, such as `http.port` or `db.pool.zz`, and the file.
- Nested structs merge field by field with the other layers. See [Layers and precedence](../concepts/layers.md).

[Supported types](../concepts/types.md) lists how each type is written in a file.

## Unknown keys

A key in the file that matches no field is either an error or ignored, and the language decides which. In Go the decoder owns the choice, and some decoders reject unknown keys while some ignore them unless asked. In Rust the config type owns it, and an unknown key is an error in every format unless the type allows unknown keys. A misspelled key that is ignored has no effect, and the field keeps its value from a lower layer. A rejected key is reported with its full dotted path. Pick the strict behavior when a typo in a config file should stop the program.

## Key case

Decoders differ on whether a key must match the case of the field name. Most match exactly. At least one TOML decoder matches without regard to case. In Rust, keys match exactly in every format. A file that works in one format can then fail when it is converted to another, so write keys in the same case the config uses.

## Duplicate keys

A key that appears twice in one file is handled by the decoder, so the result depends on the language and the format: some decoders reject it, and some keep the last value. In Rust, a duplicate key for a struct field is a decode error.

## Pitfalls

**A value of the wrong type.** The error names the dotted path of the field and the file. A string `"9090"` for a port is an error, even though it looks like a number.

**A format the program does not read.** A file in a format the program does not read fails to load. Set the program up for every format a user might pass to `--config`.

**Key case.** A file that works as TOML can fail as JSON when its keys differ in case from the field names.

## Go

### JSON

With no `Decoders` in `FileOptions`, a `.json` file decodes with `encoding/json/v2` and an unknown key is an error. The program has one config file and no decoder setup:

<!-- docgen:code file=v2/examples/guides/jsonfile/main.go symbol=Config -->
```go
type Config struct {
	Timeout time.Duration `name:"timeout" default:"30s" description:"request timeout"`
	HTTP    HTTP          `name:"http"`
}
```
<!-- /docgen:code -->

<!-- docgen:code file=v2/examples/guides/jsonfile/config.json -->
```json
{
  "timeout": "45s",
  "http": {
    "port": 9090
  }
}
```
<!-- /docgen:code -->

<!-- docgen:output exec="cd v2/examples/guides/jsonfile && go run ." -->
```text
timeout = 45s
http.host = localhost
http.port = 9090
```
<!-- /docgen:output -->

### Strict and lenient

The `decoders/jsonv2` package names both behaviors. `jsonv2.Strict` rejects unknown keys, which is what a nil `Decoders` uses, and `jsonv2.Lenient` ignores them. The program switches to the lenient decoder when it is started with `--lenient`:

<!-- docgen:code file=v2/examples/guides/jsonfile/main.go region=run -->
```go
func run(args []string, getenv configulator.Getenv, out io.Writer) error {
	fs := pflag.NewFlagSet("jsonfile", pflag.ContinueOnError)
	lenient := fs.Bool("lenient", false, "ignore unknown keys in the JSON file")

	opts := &configulator.FileOptions{Search: []string{"config.json"}}
	c := configulator.New(ConfigSchema()).
		WithEnviron(getenv).
		WithFile(opts)
	cpflag.Bind(c, fs, ConfigPFlagHooks(), nil)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, pflag.ErrHelp) {
			return nil
		}
		return err
	}
	if *lenient {
		opts.Decoders = configulator.Decoders{".json": jsonv2.Lenient}
	}

	cfg, err := c.Load()
	if err != nil {
		return err
	}
	_, err = fmt.Fprint(out, cfg.PrintConfig())
	return err
}
```
<!-- /docgen:code -->

`extra.json` has an `http.tls` key that the struct does not have. The strict decoder reports it with its full dotted path:

<!-- docgen:code file=v2/examples/guides/jsonfile/extra.json -->
```json
{
  "timeout": "45s",
  "http": {
    "port": 9090,
    "tls": true
  }
}
```
<!-- /docgen:code -->

<!-- docgen:output exec="cd v2/examples/guides/jsonfile && go run . --config extra.json" exit=1 -->
```text
error: decoding extra.json: http.tls: unknown key
exit status 1
```
<!-- /docgen:output -->

With `--lenient`, the same file loads and `http.tls` is dropped:

<!-- docgen:output exec="cd v2/examples/guides/jsonfile && go run . --config extra.json --lenient" -->
```text
timeout = 45s
http.host = localhost
http.port = 9090
```
<!-- /docgen:output -->

### TOML

TOML has no built-in decoder, so register one for the `.toml` extension. TOML needs `github.com/pelletier/go-toml/v2`, and `toml.Unmarshal` from it has the signature that `Decoders` takes:

<!-- docgen:code file=v2/examples/guides/tomlfile/config.toml -->
```toml
timeout = "45s"

[db]
url = "postgres://alice@db.example.com/app"
pool = 20
```
<!-- /docgen:code -->

<!-- docgen:code file=v2/examples/guides/tomlfile/main.go region=run -->
```go
func run(args []string, getenv configulator.Getenv, out io.Writer) error {
	fs := pflag.NewFlagSet("tomlfile", pflag.ContinueOnError)
	strict := fs.Bool("strict", false, "reject unknown keys in the TOML file")

	opts := &configulator.FileOptions{
		Search:   []string{"config.toml"},
		Decoders: configulator.Decoders{".toml": toml.Unmarshal},
	}
	c := configulator.New(ConfigSchema()).
		WithEnviron(getenv).
		WithFile(opts)
	cpflag.Bind(c, fs, ConfigPFlagHooks(), nil)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, pflag.ErrHelp) {
			return nil
		}
		return err
	}
	if *strict {
		opts.Decoders[".toml"] = strictTOML
	}

	cfg, err := c.Load()
	if err != nil {
		return err
	}
	_, err = fmt.Fprint(out, cfg.PrintConfig())
	return err
}
```
<!-- /docgen:code -->

<!-- docgen:output exec="cd v2/examples/guides/tomlfile && go run ." -->
```text
timeout = 45s
db.url = postgres://alice@db.example.com/app
db.pool = 20
```
<!-- /docgen:output -->

go-toml ignores unknown keys by default. A decoder with `DisallowUnknownFields` rejects them, and any function with the signature of `Unmarshal` can be a decoder:

<!-- docgen:code file=v2/examples/guides/tomlfile/main.go region=strict -->
```go
func strictTOML(b []byte, v any) error {
	d := toml.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	return d.Decode(v)
}
```
<!-- /docgen:code -->

`extra.toml` has a misspelled `pol` key next to `pool`. The default decoder loads it and the misspelled key has no effect. With `--strict`, the load fails:

<!-- docgen:output exec="cd v2/examples/guides/tomlfile && go run . --config extra.toml" -->
```text
timeout = 30s
db.url = postgres://localhost/app
db.pool = 20
```
<!-- /docgen:output -->

<!-- docgen:output exec="cd v2/examples/guides/tomlfile && go run . --config extra.toml --strict" exit=1 -->
```text
error: decoding extra.toml: strict mode: fields in the document are missing in the target struct
exit status 1
```
<!-- /docgen:output -->

### YAML

YAML needs a decoder library as well, and the program registers `.yaml` and `.yml` as two entries. [Load a config file](load-a-config-file.md) shows a complete YAML program.

### How decoders are chosen

- In Go, the decoder decides whether unknown keys are rejected: `jsonv2.Strict` rejects them, and go-toml and the YAML decoder in the examples ignore them unless set up otherwise.
- `Decoders` is a map from a lower-case extension to a function, matched literally, so one program can accept `.json`, `.toml` and `.yaml` at once, and `--config` picks the decoder from the file name.
- Setting `Decoders` replaces the default. A program that registers only `.toml` no longer reads `.json` files. Add `".json": jsonv2.Strict` to the map to keep it.
- JSON decoding is strict about types, as `encoding/json/v2` is. json/v2 and goccy/go-yaml match keys exactly, and go-toml matches them without regard to case.

### Go pitfalls

**A value of the wrong type in JSON.** `badport.json` has `"port": "9090"` in place of a number:

<!-- docgen:output exec="cd v2/examples/guides/jsonfile && go run . --config badport.json" exit=1 -->
```text
error: http.port: cannot parse "9090" from badport.json: expected a number, got string
exit status 1
```
<!-- /docgen:output -->

**A value of the wrong type in TOML.** The error comes from go-toml and names the file, but the type it mentions is a generated copy of the struct, not your type. `badpool.toml` has `pool = "20"`:

<!-- docgen:output exec="cd v2/examples/guides/tomlfile && go run . --config badpool.toml" exit=1 -->
```text
error: decoding badpool.toml: toml: cannot decode TOML string into struct field main.dBShadow.Pool of type uint16
exit status 1
```
<!-- /docgen:output -->

**A decoder map with no entry for the extension.** The error is `no decoder configured for ".json"`. Register every extension a user might pass to `--config`.

### Go reference

- [Load a config file](load-a-config-file.md) for search paths, `--config` and empty files.
- [Package decoders/jsonv2](../reference/go/jsonv2.md) for the decoder functions.
- [Errors](../reference/go/errors.md) for `DecodeError`, `ParseError` and `UnknownKeyError`.
- [Package configulator](../reference/go/configulator.md) for `FileOptions`.

<!-- docgen:include repo=rust file=docs/guides/file-formats.md section=Rust level=2 -->
## Rust

### One loader per format

`serde_loader` turns any serde format into a `FileLoader`. Pass a closure that calls the format crate. The config struct needs no `Deserialize` of its own, because the derive generates the type that serde reads:

```rust
let yaml = FileOptions::<AppConfig> {
    explicit: Some("docs-examples/data/app.yaml".into()),
    ..FileOptions::new(serde_loader(|s| serde_yaml_ng::from_str(s)))
};
let toml = FileOptions::<AppConfig> {
    explicit: Some("docs-examples/data/app.toml".into()),
    ..FileOptions::new(serde_loader(|s| toml::from_str(s)))
};
let json = FileOptions::<AppConfig> {
    explicit: Some("docs-examples/data/app.json".into()),
    ..FileOptions::new(serde_loader(|s| serde_json::from_str(s)))
};
let commented = FileOptions::<AppConfig> {
    explicit: Some("docs-examples/data/app-commented.json".into()),
    ..FileOptions::new(Box::new(CommentedJson))
};
```

The `Cargo.toml` of the program lists the crates: `serde_yaml_ng` for YAML, `toml` for TOML and `serde_json` for JSON. The three files hold the same settings:

```yaml
log-level: warn
http:
  host: example.com
  port: 8443
```

```toml
log-level = "warn"

[http]
host = "example.com"
port = 8443
```

```json
{
  "log-level": "warn",
  "http": {
    "host": "example.com",
    "port": 8443
  }
}
```

```text
yaml: warn example.com:8443
toml: warn example.com:8443
json: warn example.com:8443
commented json: warn localhost:8443
```

### Choose the format by extension

`FileOptions` holds one loader, and it decodes every path. There is no map of extensions. To accept `--config app.toml` and `--config app.yaml`, pick the loader from the path before you build the options. This function matches the extension:

```rust
pub fn loader_for<C>(path: &std::path::Path) -> Box<dyn FileLoader<C>>
where
    C: HasShadow + 'static,
    C::Shadow: DeserializeOwned,
{
    match path.extension().and_then(|e| e.to_str()) {
        Some("toml") => configulator::serde_loader(|s| toml::from_str(s)),
        Some("json") => configulator::serde_loader(|s| serde_json::from_str(s)),
        _ => configulator::serde_loader(|s| serde_yaml_ng::from_str(s)),
    }
}
```

The options use it for the explicit path:

```rust
let options = FileOptions::<AppConfig> {
    explicit: Some(path.clone()),
    ..FileOptions::new(loader_for(&path))
};
let result = Configulator::<AppConfig>::new()
    .with_file(options)
    .load_without_validation();
```

This works for a path the program knows when it builds the options, such as one from its own environment variable. `--config` is parsed during the load, after the options exist, so the loader cannot depend on it. To accept any format from `--config`, implement `FileLoader` yourself. It receives only the file contents, so it has to detect the format from the contents.

### Strict types

Scalar types are strict in every format. A quoted number for a port is an error, and the message names the key and the file:

```text
decoding docs-examples/data/formats-wrong-type.yaml: http.port: invalid type: string "8443", expected an integer at line 2 column 9
decoding docs-examples/data/formats-wrong-type.json: http.port: invalid type: string "8443", expected an integer at line 3 column 18
```

TOML adds the source lines to its own message:

```text
decoding docs-examples/data/formats-wrong-type.toml: http.port: invalid type: string "8443", expected an integer at line 4, column 8
```

### Unknown keys

An unknown key is an error in every format. The message has the key and the keys the struct has. Add `#[configulator(allow_unknown_fields)]` on the struct to ignore unknown keys. See [Derive attributes](../reference/rust/attributes.md).

```text
decoding docs-examples/data/formats-unknown-key.yaml: log-levle: unknown field `log-levle`, expected `log-level` or `http`
decoding docs-examples/data/formats-unknown-key.json: log-levle: unknown field `log-levle`, expected `log-level` or `http` at line 2 column 13
decoding docs-examples/data/formats-unknown-key.toml: log-levle: unknown field `log-levle`, expected `log-level` or `http` at line 1, column 1
```

### Key case

Keys match exactly in every format. `Log-Level` does not match `log-level`:

```text
decoding docs-examples/data/formats-case.yaml: Log-Level: unknown field `Log-Level`, expected `log-level` or `http`
decoding docs-examples/data/formats-case.json: Log-Level: unknown field `Log-Level`, expected `log-level` or `http` at line 2 column 13
```

### Duplicate keys

A key that appears twice in one file is a decode error in YAML, JSON and TOML:

```text
decoding docs-examples/data/formats-duplicate.yaml: duplicate field `log-level`
decoding docs-examples/data/formats-duplicate.json: duplicate field `log-level` at line 3 column 13
decoding docs-examples/data/formats-duplicate.toml: duplicate key at line 2, column 1
```

### JSON with comments

`serde_json` rejects comments. A comment-aware format needs a loader of your own. A `FileLoader` gets the file contents and returns the shadow type, which is `C::Shadow`. This one drops lines that start with `//` and hands the rest to `serde_json`:

```rust
pub struct CommentedJson;
```

```json
// The log level of the app.
{
  "log-level": "warn",
  "http": {
    // The port to listen on.
    "port": 8443
  }
}
```

The fourth line of the output above is this file, loaded with `FileOptions::new(Box::new(CommentedJson))`. The error type is `ConfigulatorError::DecodeError`. Leave `path` empty, and the file layer fills in the file name.

### Pitfalls

- **A format the loader does not read.** A TOML file passed to a YAML loader fails with that format's parse error. Decode errors are `DecodeError`, and they name the file.
- **A wrong type.** `port: "8443"` is an error. Write `port: 8443`.
- **Key case.** A file that works in one format and fails in another has a key in the wrong case.

### Related

- [Load a config file](https://github.com/USA-RedDragon/configulator-rs/blob/16bfa9d0a2185e20563a9b0562b45a9500d67bb4/docs/guides/load-a-config-file.md) for search paths and `--config`.
- [Builder methods](../reference/rust/builder.md) for `FileOptions`, `serde_loader` and `FileLoader`.
- [Supported types](../reference/rust/types.md) for how each type is written in a file.
- [Errors](../reference/rust/errors.md) for `DecodeError`.
<!-- /docgen:include -->
