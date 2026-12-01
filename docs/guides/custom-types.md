# Use your own types

Use an IP address type from the standard library, or a type you write, as a config field. Any type that parses from text can be read from a file, an environment variable or a default, so the config holds a typed value and no string that the program has to parse later.

## One parser for every layer

A file, an environment variable and a default are all text in the end. One parser per type means every layer gives the same answer for the same text.

- A type is read through its text parser when the field is declared as that type. The generator does not run the parser, so it cannot check a default for such a field.
- A default on such a type is allowed. It is parsed each time the config loads, so a bad default is found the first time the program runs and not when the code is generated.
- A default that the parser rejects is a `ParseError` whose source is `default tag` and whose detail names the field. The same holds for the default of an element in a list or map, when the element is built.
- A value from the file, the environment or a flag that the parser rejects is an error. The message holds the parser's own text, followed by the field and the source of the value. For a secret field the value is shown as `(redacted)`.
- An empty default is an error when the code is generated. Leave the default out instead.

## Pitfalls

**An invalid value.** The error from your parser is shown after the field and the source of the value, whichever layer set it.

**A bad default.** It is raised when the config loads, not when the code is generated. Run the program once after changing a default.

**A type the generator reads as a plain number or string.** A named number type is read as a number unless the field says to use the text parser. A default that is a word, not a number, is then rejected while the code is generated.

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

<!-- docgen:output exec="cd v2/examples/guides/customtypes && MYAPP_LEVEL=loud go run . 2>&1 | sed '/^exit status/d'" -->
```text
error: level: cannot parse "loud" from MYAPP_LEVEL: unknown level "loud", want one of debug, info, warn, error
```
<!-- /docgen:output -->

The same holds for `netip.Addr`:

<!-- docgen:output exec="cd v2/examples/guides/customtypes && MYAPP_LISTEN=nope go run . 2>&1 | sed '/^exit status/d'" -->
```text
error: listen: cannot parse "nope" from MYAPP_LISTEN: ParseAddr("nope"): unable to parse IP
```
<!-- /docgen:output -->

**A bad default.** A copy of this program with `default:"loud"` on `Level` shows the `ParseError` from `Load`:

<!-- docgen:output exec="cd v2/examples/guides/customtypes/testdata/baddefault && go run . 2>&1 | sed '/^exit status/d'" -->
```text
error: level: cannot parse "loud" from default tag: unknown level "loud", want one of debug, info, warn, error
```
<!-- /docgen:output -->

**A named scalar with no `opaque` tag.** The generator treats `Level` as an integer and rejects the default `warn` while it writes code:

<!-- docgen:output exec="cd v2/examples/guides/customtypes && go tool configulator -type Config -flags none -dir testdata/missingopaque -output /dev/null 2>&1; true" -->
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
