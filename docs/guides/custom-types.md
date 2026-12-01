# Use your own types

Use an IP address type from the standard library, or a type you write, as a config field. Any type that parses from text can be read from a file, an environment variable or a default, so the config holds a typed value and no string that the program has to parse later.

## One parser for every layer

A file, an environment variable and a default are all text in the end. One parser per type means every layer gives the same answer for the same text.

- A type is read through its text parser when the field is declared as that type. The generator does not run the parser, so it cannot check a default for such a field.
- A default on such a type is allowed. It is parsed each time the config loads, so a bad default is found the first time the program runs and not when the code is generated.
- A default that the parser rejects is a parse error whose source is `default tag` and whose detail names the field. The same holds for the default of an element in a list or map, when the element is built.
- A value from the file, the environment or a flag that the parser rejects is an error. The message holds the parser's own text, followed by the field and the source of the value. For a secret field the value is shown as `(redacted)`.
- An empty default is an error when the code is generated. Leave the default out instead.

## Pitfalls

**An invalid value.** The error from your parser is shown after the field and the source of the value, whichever layer set it.

**A bad default.** It is raised when the config loads, not when the code is generated. Run the program once after changing a default.

## Go

### A type from the standard library

`netip.Addr` has an `UnmarshalText` method. Declare the field as the type and give it a `default`:

<!-- docgen:code file=v2/examples/guides/customtypes/main.go region=config -->
```go
type Config struct {
	Listen netip.Addr `name:"listen" default:"127.0.0.1" description:"address to listen on"`
	Level  Level      `name:"level" opaque:"true" default:"warn" description:"log level"`
}
```
<!-- /docgen:code -->

The generator cannot run `UnmarshalText` while it writes code, so it does not check the default of a field like `Listen`.

### A type of your own

`Level` is an integer with a name for each value. Its `UnmarshalText` method accepts the names, in any case:

<!-- docgen:code file=v2/examples/guides/customtypes/main.go region=level -->
```go
type Level int

const (
	Debug Level = iota
	Info
	Warn
	Error
)

var levelNames = []string{"debug", "info", "warn", "error"}

func (l Level) String() string { return levelNames[l] }

func (l *Level) UnmarshalText(text []byte) error {
	for i, name := range levelNames {
		if strings.EqualFold(string(text), name) {
			*l = Level(i)
			return nil
		}
	}
	return fmt.Errorf("unknown level %q, want one of %s", text, strings.Join(levelNames, ", "))
}
```
<!-- /docgen:code -->

`Level` is a named scalar. The `opaque:"true"` tag on the field in the config above tells the generator to decode it with `UnmarshalText` and not as a number. A struct, slice or map type with `UnmarshalText` is read through that method with no tag. A named scalar is a number or a string unless the field has `opaque:"true"`, and the tag is the explicit choice to use the method.

### Load it

The program loads a file, the environment, and the defaults:

<!-- docgen:code file=v2/examples/guides/customtypes/main.go region=run -->
```go
func run(args []string, getenv configulator.Getenv, out io.Writer) error {
	search := []string{"config.yaml"}
	if len(args) > 0 {
		search = args
	}
	cfg, err := configulator.New(ConfigSchema()).
		WithEnviron(getenv).
		WithEnvironmentVariables(&configulator.EnvironmentVariableOptions{Prefix: "MYAPP_"}).
		WithFile(&configulator.FileOptions{
			Search:   search,
			Decoders: configulator.Decoders{".yaml": yaml.Unmarshal},
		}).
		Load()
	if err != nil {
		return err
	}
	_, err = fmt.Fprint(out, cfg.PrintConfig())
	return err
}
```
<!-- /docgen:code -->

<!-- docgen:code file=v2/examples/guides/customtypes/config.yaml -->
```yaml
level: error
```
<!-- /docgen:code -->

<!-- docgen:output exec="cd v2/examples/guides/customtypes && go run ." -->
```text
listen = 127.0.0.1
level = error
```
<!-- /docgen:output -->

With the file name changed to one that is not there, `level` takes the default `warn` and `listen` takes `127.0.0.1`:

<!-- docgen:output exec="cd v2/examples/guides/customtypes && go run . absent.yaml" -->
```text
listen = 127.0.0.1
level = warn
```
<!-- /docgen:output -->

Environment variables go through the same `UnmarshalText` method:

<!-- docgen:output exec="cd v2/examples/guides/customtypes && MYAPP_LISTEN=10.0.0.1 MYAPP_LEVEL=DEBUG go run ." -->
```text
listen = 10.0.0.1
level = debug
```
<!-- /docgen:output -->

### Go pitfalls

**An invalid value:**

<!-- docgen:output exec="cd v2/examples/guides/customtypes && env MYAPP_LEVEL=loud go run ." exit=1 -->
```text
error: level: cannot parse "loud" from MYAPP_LEVEL: unknown level "loud", want one of debug, info, warn, error
exit status 1
```
<!-- /docgen:output -->

The same holds for `netip.Addr`:

<!-- docgen:output exec="cd v2/examples/guides/customtypes && env MYAPP_LISTEN=nope go run ." exit=1 -->
```text
error: listen: cannot parse "nope" from MYAPP_LISTEN: ParseAddr("nope"): unable to parse IP
exit status 1
```
<!-- /docgen:output -->

**A bad default.** A copy of this program with `default:"loud"` on `Level` shows the `ParseError` from `Load`:

<!-- docgen:output exec="cd v2/examples/guides/customtypes/testdata/baddefault && go run ." exit=1 -->
```text
error: level: cannot parse "loud" from default tag: unknown level "loud", want one of debug, info, warn, error
exit status 1
```
<!-- /docgen:output -->

**A named scalar with no `opaque` tag.** The generator treats `Level` as an integer and rejects the default `warn` while it writes code:

<!-- docgen:output exec="cd v2/examples/guides/customtypes && go tool configulator -type Config -flags none -dir testdata/missingopaque -output /dev/null" exit=1 -->
```text
configulator: Config.Level: default:"warn": strconv.ParseInt: parsing "warn": invalid syntax
```
<!-- /docgen:output -->

**A type with both `UnmarshalText` and `UnmarshalJSON`.** The decoders dispatch differently on it, so the generator warns.

### Go reference

- [Struct tags](../reference/go/struct-tags.md) for `opaque` and `default`.
- [Errors](../reference/go/errors.md) for `ParseError`.
- [Package configulator](../reference/go/configulator.md) for the Go API.
- [Supported types](../concepts/types.md) for the full list of types.
- [Read environment variables](environment-variables.md) and [Load a config file](load-a-config-file.md) for the other layers.

<!-- docgen:include repo=rust file=docs/guides/custom-types.md section=Rust level=2 -->
## Rust

### A type from the standard library

`IpAddr`, `SocketAddr` and `PathBuf` are leaves with no extra code. So are the built-in `configulator::Duration`, which reads Go's syntax such as `1h30m`, and `Complex64`, which reads `1+2i`:

```rust
#[derive(Config, Debug)]
pub struct StdTypes {
    #[configulator(name = "bind", default = "::1", description = "address to bind")]
    pub bind: IpAddr,

    #[configulator(name = "timeout", default = "1h30m", description = "request timeout")]
    pub timeout: Duration,

    #[configulator(name = "gain", default = "1+2i", description = "signal gain")]
    pub gain: Complex64,
}
```

```rust
fn std_types() {
    match Configulator::<StdTypes>::new().load_without_validation() {
        Ok(c) => print!("{}", c.print_config()),
        Err(e) => println!("{e}"),
    }
}
```

```text
bind = ::1
timeout = 1h30m0s
gain = (1+2i)
```

A value that the type rejects is a parse error with the type's own message:

```text
bind: cannot parse "localhost" from MYAPP_BIND: invalid IP address syntax
```

### A type of your own

Implement `FromStr` and `Default`. `Level` parses a level name and gives its reason in `Err`:

```rust
#[derive(Debug, Clone, Copy, PartialEq, Eq, Default)]
pub enum Level {
    Debug,
    #[default]
    Info,
    Warn,
}
```

```rust
impl FromStr for Level {
    type Err = String;

    fn from_str(s: &str) -> Result<Self, Self::Err> {
        match s.to_ascii_lowercase().as_str() {
            "debug" => Ok(Self::Debug),
            "info" => Ok(Self::Info),
            "warn" => Ok(Self::Warn),
            other => Err(format!(
                "unknown level {other:?}, expected debug, info or warn"
            )),
        }
    }
}
```

`Display` or `Debug` is what `print_config()` uses to show the value. `Level` has `Display` as well:

```rust
impl fmt::Display for Level {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.write_str(match self {
            Self::Debug => "debug",
            Self::Info => "info",
            Self::Warn => "warn",
        })
    }
}
```

The `Worker` config uses `Level`, `SocketAddr`, `Duration` and `PathBuf`, and a `Token` type of its own:

```rust
#[derive(Config, Debug)]
pub struct Worker {
    #[configulator(name = "level", default = "info", description = "log level")]
    pub level: Level,

    #[configulator(
        name = "listen",
        default = "127.0.0.1:9000",
        description = "address to listen on"
    )]
    pub listen: SocketAddr,

    #[configulator(name = "timeout", default = "30s", description = "request timeout")]
    pub timeout: Duration,

    #[configulator(
        name = "data-dir",
        default = "/var/lib/example",
        description = "where data lives"
    )]
    pub data_dir: PathBuf,

    #[configulator(name = "token", description = "API token")]
    pub token: Token,
}
```

### Load it

A file reads the value as text, so `DEBUG` is parsed by `Level::from_str`:

```yaml
level: DEBUG
listen: 0.0.0.0:9443
timeout: 1m30s
token: tok_a1b2c3
```

```rust
fn worker() {
    let loaded = Configulator::<Worker>::new()
        .with_file(FileOptions {
            explicit: Some("docs-examples/data/worker.yaml".into()),
            ..FileOptions::new(serde_loader(|s| serde_yaml_ng::from_str(s)))
        })
        .load_without_validation();
    match loaded {
        Ok(w) => print!("{}", w.print_config()),
        Err(e) => println!("{e}"),
    }
}
```

```text
level = debug
listen = 0.0.0.0:9443
timeout = 1m30s
data-dir = /var/lib/example
token = Token("a1b2c3")
```

`Token` has `Debug` and no `Display`, so `print_config()` shows its `Debug` text. The other fields use `Display`.

### Rust pitfalls

**A default is parsed at every load.** `default = "info"` on `level` runs `Level::from_str("info")` each time the config loads. The derive does not run your parser at compile time. A default that the parser rejects fails every load, with the source `default tag`:

```rust
fn bad_default() {
    match Configulator::<BadLevelDefault>::new().load_without_validation() {
        Ok(c) => print!("{}", c.print_config()),
        Err(ConfigulatorError::ParseError { source, .. }) => println!("source: {source}"),
        Err(e) => println!("{e}"),
    }
    if let Err(e) = Configulator::<BadLevelDefault>::new().load_without_validation() {
        println!("{e}");
    }
}
```

```rust
#[derive(Config, Debug)]
pub struct BadLevelDefault {
    #[configulator(name = "level", default = "loud", description = "log level")]
    pub level: Level,
}
```

```text
source: default tag
level: cannot parse "loud" from default tag: unknown level "loud", expected debug, info or warn
```

**An invalid value from the environment.** The message holds the field, the value, the variable and your parser's text:

```text
level: cannot parse "loud" from MYAPP_LEVEL: unknown level "loud", expected debug, info or warn
```

The match ignores case, so `WARN` loads as `warn`:

```text
level = warn
```

**An invalid value from a file.** The same parser rejects it, and the error is a decode error that names the file:

```text
decoding docs-examples/data/level-loud.yaml: level: unknown level "loud", expected debug, info or warn at line 1 column 8
```

**A number in a file.** A file value for a `FromStr` type must be a string. A YAML number is a decode error,. Write the value as a string:

```yaml
level: 3
```

```text
decoding docs-examples/data/level-number.yaml: level: invalid type: integer `3`, expected a string at line 1 column 8
```

**No `Debug` or `Display`.** The type still loads, and `print_config()` shows `(no Debug impl)`:

```rust
#[derive(Default)]
pub struct Plain(pub u32);
```

```text
limit = (no Debug impl)
```

### Related

- [Supported types](../reference/rust/types.md) lists every built-in type and its forms.
- [Attributes](../reference/rust/attributes.md) for `default`.
- [Errors](../reference/rust/errors.md) for `ParseError` and `DecodeError`.
<!-- /docgen:include -->
