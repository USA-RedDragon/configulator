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
