# Validate a config

Check rules that types cannot express, such as a port range or two fields that must be set together, with a validation check that runs on the finished config.

## When validation runs

Validation runs once, after every layer is merged: defaults, file, environment and flags. It sees the same values the program will use, including values that came from defaults, so a default that breaks a rule fails on every start that sets nothing else. Run the program once after you change a default.

Validation cannot say which layer a bad value came from. For that, read the report described in [See where a value came from](report.md).

## Required and validation are different checks

A required field and a validation check look at different things.

- A required field fails when no layer set the field, whatever its value. It is a check of presence.
- A validation check sees the finished config and judges values and relations between fields. It is a check of value.

The required check happens before validation, and it also happens when validation is skipped. A required field set to the empty string counts as set, so the validation check is the place to reject an empty value. A required field that is unset fails the load first, so validation never sees it, and a validation rule is the wrong place to test for it. See [Require a setting](required-settings.md).

## The error is returned as it is

The error that the validation check returns comes back from the load unchanged. The loader does not wrap it in one of its own error types. A custom error type or a sentinel value from your package therefore matches with the usual error matching of the language. The load also returns the config next to the error, so the program can still read the fields that loaded.

## Skip validation

A tool that prints or repairs a bad config can run every layer and skip the validation check. All other checks still run, including required fields and parse errors.

Skipping the check at run time is a different thing from generating a config type that has no validation check at all. The second one makes sense for a type with nothing to check, and the load then returns without a check.

## Pitfalls

**Checking a required field in the validation check.** Validation does not run when the load fails earlier, so a required field that is unset never reaches it.

**A default that breaks a rule.** See above: validation runs on defaults too.

## Related

- [See where a value came from](report.md) names the layer of each value.
- [Handle load errors](load-errors.md) lists the errors that the load returns.
- [Require a setting](required-settings.md) covers required fields.
- [Layers and precedence](../concepts/layers.md) describes the order of the layers.
- [Errors reference](../reference/go/errors.md) describes each error type.

## Go

### 1. Add the Validate method

Add a `Validate() error` method to the config type. The generator requires the method. A config type without one fails at `go generate`, unless the command runs with `-no-validate`. The struct for this guide has a required token, a port and an optional TLS pair:

<!-- docgen:code file=v2/examples/guides/validate/main.go symbol=Config -->
```go
type Config struct {
	Token string `name:"token" required:"true" secret:"true" description:"API token"`
	HTTP  HTTP   `name:"http"`
	TLS   TLS    `name:"tls"`
}
```
<!-- /docgen:code -->

`Validate` has a value receiver and returns `nil` for a good config. It can return any error. This one returns its own type, so callers can match it:

<!-- docgen:code file=v2/examples/guides/validate/main.go symbol=ValidationError -->
```go
type ValidationError struct {
	Field  string
	Reason string
}
```
<!-- /docgen:code -->

<!-- docgen:code file=v2/examples/guides/validate/main.go region=validate -->
```go
func (c Config) Validate() error {
	if c.HTTP.Port < 1024 {
		return &ValidationError{Field: "http.port", Reason: "must be 1024 or higher"}
	}
	if (c.TLS.Cert == "") != (c.TLS.Key == "") {
		return &ValidationError{Field: "tls", Reason: "cert and key must be set together"}
	}
	return nil
}
```
<!-- /docgen:code -->

### 2. Load and handle the error

<!-- docgen:code file=v2/examples/guides/validate/main.go region=run -->
```go
func run(getenv configulator.Getenv, skipValidation bool, out io.Writer) error {
	c := configulator.New(ConfigSchema()).
		WithEnvironmentVariables(&configulator.EnvironmentVariableOptions{Prefix: "MYAPP_"}).
		WithEnviron(getenv)

	load := c.Load
	if skipValidation {
		load = c.LoadWithoutValidation
	}
	cfg, err := load()
	if err != nil {
		var ve *ValidationError
		if errors.As(err, &ve) {
			fmt.Fprintf(out, "field %s failed validation\n", ve.Field)
		}
		return err
	}
	_, err = fmt.Fprint(out, cfg.PrintConfig())
	return err
}
```
<!-- /docgen:code -->

`errors.As` finds the `ValidationError`. The error is the value that `Validate` returned, with no wrapper around it, so `errors.Is` works for a sentinel as written. `Load` returns the config next to the error.

A valid config prints:

<!-- docgen:output exec="cd v2/examples/guides/validate && MYAPP_TOKEN=abc123 go run ." -->
```text
token = (redacted)
http.host = localhost
http.port = 8080
tls.cert = 
tls.key = 
```
<!-- /docgen:output -->

The token is hidden because the field is tagged `secret:"true"`. A port below 1024 fails the first rule:

<!-- docgen:output exec="cd v2/examples/guides/validate && MYAPP_TOKEN=abc123 MYAPP_HTTP_PORT=80 go run ." -->
```text
field http.port failed validation
error: invalid config: http.port: must be 1024 or higher
```
<!-- /docgen:output -->

A cert without a key fails the second:

<!-- docgen:output exec="cd v2/examples/guides/validate && MYAPP_TOKEN=abc123 MYAPP_TLS_CERT=cert.pem go run ." -->
```text
field tls failed validation
error: invalid config: tls: cert and key must be set together
```
<!-- /docgen:output -->

### 3. Skip validation

`LoadWithoutValidation` runs every layer and skips `Validate`. The program in this guide switches to it when `MYAPP_SKIP_VALIDATION` is set:

<!-- docgen:output exec="cd v2/examples/guides/validate && MYAPP_TOKEN=abc123 MYAPP_HTTP_PORT=80 MYAPP_SKIP_VALIDATION=1 go run ." -->
```text
token = (redacted)
http.host = localhost
http.port = 80
tls.cert = 
tls.key = 
```
<!-- /docgen:output -->

The generator flag `-no-validate` lets a config type exist without a `Validate` method at all. With the flag, `Load` loads and returns without a check.

### Validate and required

A required field is checked inside `Load`, before `Validate`, and it is checked by `LoadWithoutValidation` too:

<!-- docgen:output exec="cd v2/examples/guides/validate && MYAPP_SKIP_VALIDATION=1 go run ." -->
```text
error: token: required but not set by any layer
```
<!-- /docgen:output -->

The missing token is a `RequiredError`.

### Go pitfalls

**Forgetting the method.** The generator checks for it:

<!-- docgen:output exec="scripts/docs-run.sh -x 1 v2/examples/guides/validate/testdata/novalidate go generate" -->
```text
configulator: Config: no Validate() error method; add one or pass -no-validate
main.go:3: running "go": exit status 1
```
<!-- /docgen:output -->

See [Package configulator](../reference/go/configulator.md) for `Load` and `LoadWithoutValidation`.
