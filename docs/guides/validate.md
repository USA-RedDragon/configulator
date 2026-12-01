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

## The error comes back to the caller

The loader returns the error from the validation check to the caller, and you can recover your own error type from it. Whether the error is wrapped, and whether a config comes back next to it, depends on the language.

## Skip validation

A tool that prints or repairs a bad config can run every layer and skip the validation check. All other checks still run, including required fields and parse errors.

A type with nothing to check can have an empty check.

## Pitfalls

**Checking a required field in the validation check.** Validation does not run when the load fails earlier, so a required field that is unset never reaches it.

**A default that breaks a rule.** See above: validation runs on defaults too.

## Related

- [See where a value came from](report.md) names the layer of each value.
- [Handle load errors](load-errors.md) lists the errors that the load returns.
- [Require a setting](required-settings.md) covers required fields.
- [Layers and precedence](../concepts/layers.md) describes the order of the layers.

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

<!-- docgen:output exec="cd v2/examples/guides/validate/testdata/novalidate && go generate" exit=1 -->
```text
configulator: Config: no Validate() error method; add one or pass -no-validate
main.go:3: running "go": exit status 1
```
<!-- /docgen:output -->

See [Package configulator](../reference/go/configulator.md) for `Load` and `LoadWithoutValidation`, and [Errors](../reference/go/errors.md) for each error type.

<!-- docgen:include repo=rust file=docs/guides/validate.md section=Rust level=2 -->
## Rust

### 1. Implement `Validate`

`Configulator::load()` requires the config type to implement `Validate`. The hook returns `Result<(), Box<dyn Error + Send + Sync>>`. This one rejects a privileged port and a certificate without a key, and returns its own error type:

```rust
#[derive(Debug)]
pub struct ValidationFailure {
    pub field: &'static str,
    pub reason: &'static str,
}
```

```rust
impl Validate for ValidateApp {
    fn validate(&self) -> Result<(), Box<dyn std::error::Error + Send + Sync>> {
        if self.http.port < 1024 {
            return Err(Box::new(ValidationFailure {
                field: "http.port",
                reason: "must be 1024 or higher",
            }));
        }
        if self.tls.cert.is_empty() != self.tls.key.is_empty() {
            return Err(Box::new(ValidationFailure {
                field: "tls",
                reason: "cert and key must be set together",
            }));
        }
        Ok(())
    }
}
```

A type with nothing to check implements the trait with `Ok(())`. A missing impl is a compile error at the `load()` call, because of the trait bound.

### 2. Load and handle the error

`load()` runs the hook after the required check. A failure comes back as `ConfigulatorError::ValidationError(Box<dyn Error + Send + Sync>)`. No config is returned with it. The `Display` text is the hook's message prefixed with `validation error: `, and `downcast_ref` on the boxed error gives your own type back:

```rust
fn run(env: HashMap<String, String>, skip_validation: bool) {
    let loader = Configulator::<ValidateApp>::new()
        .with_environment_variables(options())
        .with_env_vars(env);
    let loaded = if skip_validation {
        loader.load_without_validation()
    } else {
        loader.load()
    };
    match loaded {
        Ok(cfg) => print!("{}", cfg.print_config()),
        Err(ConfigulatorError::ValidationError(inner)) => {
            if let Some(failure) = inner.downcast_ref::<ValidationFailure>() {
                println!("field {} failed validation", failure.field);
            }
            println!("error: {}", ConfigulatorError::ValidationError(inner));
        }
        Err(e) => println!("error: {e}"),
    }
}
```

With the token set and no other setting, the defaults pass:

```text
token = (redacted)
http.host = localhost
http.port = 8080
tls.cert = 
tls.key = 
```

`MYAPP_HTTP_PORT=80` breaks the first rule:

```text
field http.port failed validation
error: validation error: http.port: must be 1024 or higher
```

`MYAPP_TLS_CERT` without a key breaks the second:

```text
field tls failed validation
error: validation error: tls: cert and key must be set together
```

### 3. Skip validation

`load_without_validation()` runs every layer and every other check, and skips the hook. Here the same bad port loads:

```text
token = (redacted)
http.host = localhost
http.port = 80
tls.cert = 
tls.key = 
```

### Validate and required

The required check runs first, and it runs when validation is skipped. With no token, the load fails with the required error, and `validate` never runs:

```text
error: token: required but not set by any layer
```

### Rust pitfalls

**A default that breaks a rule.** The hook sees defaults too. This config has `default = "80"` on a port that the rule rejects, so every load fails, whatever the file, the environment and the flags say about other fields:

```rust
fn bad_default() {
    match Configulator::<ValidateBadDefault>::new().load() {
        Ok(cfg) => print!("{}", cfg.print_config()),
        Err(e) => println!("error: {e}"),
    }
}
```

```text
error: validation error: port: must be 1024 or higher
```

**Expecting a config next to the error.** `load()` returns `Result<C, ConfigulatorError>`. On a validation error there is no `C`. Call `load_without_validation()` when a tool must inspect a config that fails its rules.

**A string error loses its type.** `Err(format!(...).into())` works, and `downcast_ref` to a type you own then finds nothing. Return a named error type when the caller needs to branch on the failure.

### Related

- [Errors](../reference/rust/errors.md) for `ValidationError` and the other variants.
- [Builder methods](../reference/rust/builder.md) for `load`, `load_without_validation` and `load_with_report`.
- [Require a setting](https://github.com/USA-RedDragon/configulator-rs/blob/16bfa9d0a2185e20563a9b0562b45a9500d67bb4/docs/guides/required-settings.md) for the check that runs before validation.
<!-- /docgen:include -->
