# Require a setting

Make loading fail when a field has no value from any layer. A required field with a value from a file, an environment variable, a flag, or a default passes. A field that no layer sets returns a required-field error that names it.

## How the check works

The check runs after every layer, so a value from any layer counts. The operator can supply a required setting in a file, in the environment or as a flag.

The error carries the dotted path of the missing setting, such as `db.url`, so a program can print a message in its own words or let the default text through. The default text reads `db.url: required but not set by any layer`.

A required field that also has a default is always satisfied, because the default is a layer that sets it. Use `required` for settings that have no sensible default, such as a database URL.

## The optional struct rule

An optional struct stays unset until a layer sets one of its fields. While it is unset, its required fields are not checked, so a program can run without it. Once a layer sets any field in it, every required field inside it must be set as well. This keeps a feature switch simple: the feature is off until someone configures it, and from then on it must be complete.

A struct that is not optional is always present, so its required fields are always checked. To make a feature mandatory, use a plain struct and not an optional one.

Required fields in list elements are checked for each element.

## Pitfalls

**An empty value counts as set.** `MYAPP_REGION=` in the environment sets `region` to the empty string, and the required check passes. Check for the empty string in the validation hook if that matters.

**A default on a required field.** The default satisfies the check, so the field is never reported. Remove the default if the operator must choose.

**A required field in an optional struct.** It is checked only when the struct is present.

**A failed validation is a different error.** The validation hook runs after the required check and reports its own error kind. See [Validate the config](validate.md).

## Go

### Tag the fields

`region` and `db.url` are required. `cache` is an optional struct, a pointer, and its `addr` is required only when the struct is present:

<!-- docgen:code file=v2/examples/guides/required/main.go symbol=Config -->
```go
type Config struct {
	Region string `name:"region" required:"true" description:"cloud region"`
	DB     DB     `name:"db"`
	Cache  *Cache `name:"cache"`
}
```
<!-- /docgen:code -->

<!-- docgen:code file=v2/examples/guides/required/main.go symbol=Cache -->
```go
type Cache struct {
	Addr string `name:"addr" required:"true" description:"cache address"`
	TTL  string `name:"ttl" default:"5m" description:"entry lifetime"`
}
```
<!-- /docgen:code -->

### Match the error

`Load` returns `*configulator.RequiredError`. The program matches it with `errors.As` and prints the path of the missing setting, which is what a program uses to give the operator a message:

<!-- docgen:code file=v2/examples/guides/required/main.go region=run -->
```go
func run(args []string, getenv configulator.Getenv, out io.Writer) error {
	fs := pflag.NewFlagSet("required", pflag.ContinueOnError)
	c := configulator.New(ConfigSchema()).
		WithEnviron(getenv).
		WithEnvironmentVariables(&configulator.EnvironmentVariableOptions{Prefix: "MYAPP_"}).
		WithFile(&configulator.FileOptions{
			Search:   []string{"config.yaml"},
			Decoders: configulator.Decoders{".yaml": yaml.Unmarshal},
		})
	cpflag.Bind(c, fs, ConfigPFlagHooks(), nil)
	if err := fs.Parse(args); err != nil {
		return err
	}
	cfg, err := c.Load()
	var missing *configulator.RequiredError
	if errors.As(err, &missing) {
		fmt.Fprintf(out, "missing setting: %s\n", missing.Path)
		return nil
	}
	if err != nil {
		return err
	}
	_, err = fmt.Fprint(out, cfg.PrintConfig())
	return err
}
```
<!-- /docgen:code -->

The file sets `region`:

<!-- docgen:code file=v2/examples/guides/required/config.yaml -->
```yaml
region: us-east-1
```
<!-- /docgen:code -->

Nothing sets `db.url`, so the load fails:

<!-- docgen:output exec="cd v2/examples/guides/required && go run ." -->
```text
missing setting: db.url
```
<!-- /docgen:output -->

Set it with an environment variable and the load passes. The `cache` struct stays unset:

<!-- docgen:output exec="cd v2/examples/guides/required && MYAPP_DB_URL=postgres://db.example.com/app go run ." -->
```text
region = us-east-1
db.url = postgres://db.example.com/app
db.pool = 10
cache = <unset>
```
<!-- /docgen:output -->

Without the `errors.As` branch, the same failure is an error whose text reads `db.url: required but not set by any layer`.

### The optional struct rule

A pointer to a struct is `nil` until a layer sets one of its fields. Setting only `cache.ttl` makes `cache` present, and `cache.addr` is then missing:

<!-- docgen:output exec="cd v2/examples/guides/required && MYAPP_DB_URL=x go run . --cache.ttl=1m" -->
```text
missing setting: cache.addr
```
<!-- /docgen:output -->

Setting `cache.addr` as well passes, and `cache.ttl` takes its default:

<!-- docgen:output exec="cd v2/examples/guides/required && MYAPP_DB_URL=x MYAPP_CACHE_ADDR=cache.example.com:6379 go run . --cache.ttl=1m" -->
```text
region = us-east-1
db.url = x
db.pool = 10
cache.addr = cache.example.com:6379
cache.ttl = 1m
```
<!-- /docgen:output -->

### Go pitfalls

**An empty value counts as set:**

<!-- docgen:output exec="cd v2/examples/guides/required && MYAPP_DB_URL=x MYAPP_REGION= go run ." -->
```text
region = 
db.url = x
db.pool = 10
cache = <unset>
```
<!-- /docgen:output -->

**Only one error per load.** `Load` reports the first missing setting it finds. Fixing it can reveal the next.

### Go reference

- [Struct tags](../reference/go/struct-tags.md) for `required`.
- [Errors](../reference/go/errors.md) for `RequiredError`.
- [Layers and precedence](../concepts/layers.md) for the layers that count as setting a field.
- [Mark secrets](secrets.md) for fields that are both required and secret.
- [Package configulator](../reference/go/configulator.md) for `Load`.

<!-- docgen:include repo=rust file=docs/guides/required-settings.md section=Rust level=2 -->
## Rust

### Mark the fields

Add `required` to the field attribute. The config has a required region, a required zone that also has a default, a required database URL, an optional cache struct with a required address, and a list of servers with a required address each:

```rust
#[derive(Config, Debug)]
pub struct RequiredApp {
    #[configulator(name = "region", required, description = "cloud region")]
    pub region: String,

    #[configulator(
        name = "zone",
        required,
        default = "a",
        description = "zone inside the region"
    )]
    pub zone: String,

    #[configulator(name = "db", nested)]
    pub db: RequiredDb,

    #[configulator(name = "cache", nested)]
    pub cache: Option<RequiredCache>,

    #[configulator(name = "servers", nested)]
    pub servers: Vec<RequiredServer>,
}
```

```rust
#[derive(Config, Debug)]
pub struct RequiredDb {
    #[configulator(name = "url", required, description = "database URL")]
    pub url: String,

    #[configulator(
        name = "pool",
        default = "10",
        description = "connections to keep open"
    )]
    pub pool: u32,
}
```

```rust
#[derive(Config, Debug)]
pub struct RequiredCache {
    #[configulator(name = "addr", required, description = "cache address")]
    pub addr: String,

    #[configulator(name = "ttl", default = "5m", description = "entry lifetime")]
    pub ttl: String,
}
```

```rust
#[derive(Config, Debug)]
pub struct RequiredServer {
    #[configulator(name = "addr", required, description = "server address")]
    pub addr: String,

    #[configulator(name = "weight", default = "1", description = "load share")]
    pub weight: u8,
}
```

A config file sets the region:

```yaml
region: us-east-1
```

### Match the error

`load()` returns `ConfigulatorError::Required { path }` for the first missing setting. The program prints the path in its own words, and then the default text:

```rust
let loader = Configulator::<RequiredApp>::new()
    .with_file(FileOptions {
        explicit: Some(file.into()),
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
    .with_cli_args(args);
let loaded = if validate {
    loader.load()
} else {
    loader.load_without_validation()
};
match loaded {
    Ok(cfg) => print!("{}", cfg.print_config()),
    Err(e) => {
        if let ConfigulatorError::Required { path } = &e {
            println!("missing setting: {path}");
        }
        println!("{e}");
    }
}
```

Nothing sets `db.url`:

```text
missing setting: db.url
db.url: required but not set by any layer
```

Set `MYAPP_DB_URL` and the load passes. The zone has a default, so it passes too, and the required check does not report it:

```text
region = us-east-1
zone = a
db.url = postgres://db.example.com/app
db.pool = 10
cache = <unset>
servers = []
```

`load_without_validation()` runs the same required check. Only the `Validate` hook is skipped:

```text
missing setting: db.url
db.url: required but not set by any layer
```

### The `Option` struct rule

`cache` is an `Option<RequiredCache>`. While no layer sets a field in it, it stays `None` and its required `addr` is not checked. The load above prints `cache = <unset>`.

A flag sets `cache.ttl`. Now the struct exists and `cache.addr` is required:

```text
missing setting: cache.addr
cache.addr: required but not set by any layer
```

With `MYAPP_CACHE_ADDR` set as well, the load passes:

```text
region = us-east-1
zone = a
db.url = x
db.pool = 10
cache.addr = cache.example.com:6379
cache.ttl = 1m
servers = []
```

A struct that is not wrapped in `Option` is always present, so its required fields are always checked. `db` is one.

### Required fields in lists and maps

A required field inside the element of a `Vec` or a map is checked for each element. The error path names the element. This file has two servers, and the second has no `addr`:

```yaml
region: us-east-1
servers:
  - addr: a.example.com
  - weight: 3
```

```text
missing setting: servers[1].addr
servers[1].addr: required but not set by any layer
```

### Rust pitfalls

**An empty value counts as set.** `MYAPP_REGION=` in the environment sets `region` to the empty string, and the required check passes. Reject an empty string in [`Validate`](https://github.com/USA-RedDragon/configulator-rs/blob/16bfa9d0a2185e20563a9b0562b45a9500d67bb4/docs/guides/validate.md) if that matters:

```text
region = 
zone = a
db.url = x
db.pool = 10
cache = <unset>
servers = []
```

**A default on a required field.** `zone` has both attributes. The default satisfies the check, so the field is never reported. Remove the default if the operator must choose.

### Related

- [Attributes](../reference/rust/attributes.md) for `required`.
- [Errors](../reference/rust/errors.md) for `Required` and the other variants.
- [Validate the config](https://github.com/USA-RedDragon/configulator-rs/blob/16bfa9d0a2185e20563a9b0562b45a9500d67bb4/docs/guides/validate.md) for checks that run after the required check.
- [Builder methods](../reference/rust/builder.md) for `load` and `load_without_validation`.
<!-- /docgen:include -->
