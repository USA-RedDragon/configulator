# Mark secrets

Mark a field as a secret so its value stays out of the printed config, out of error messages, and out of the generated documentation and flag help. The program still reads the real value from the field.

## What a secret hides

- **The printed config.** The call a program makes to log its settings at start-up prints one `path = value` line per leaf. A secret prints as `(redacted)`, whatever layer set it. A whole list or map of structs that holds a secret anywhere prints as `(redacted)` too.
- **Error messages.** No error quotes the value of a secret field, whatever layer it came from. A value that fails to parse is reported as `(redacted)`, and the message names the field and the source, such as the variable. The underlying parse error stays in the message, so its own text is the only place the error says why the value was rejected.
- **Flag help.** Help shows the default of each flag except for secret fields.
- **Generated documentation.** The Markdown table marks the field as secret and leaves the default column empty. The sample config comments out each secret and writes `(secret)` in place of the value.

The secret is still loaded from every layer, and the field holds the real value. Only the display changes.

## Why it works this way

- A config is printed in start-up logs, in bug reports and in errors. Redaction in the library means a program does not have to remember which fields to skip each time it prints.
- A default on a secret is a development value. The docs and the help omit it so a table or a help run cannot publish a credential that someone later uses in production.
- An environment variable is the usual home for a secret, because it is not written into a file in the repository. See [Read environment variables](environment-variables.md).

## Pitfalls

**Only the display is hidden.** Marking a field does not encrypt the value or stop the program from printing it. Code that formats the field itself prints it. A value passed as a flag shows in the process list of the machine, so pass secrets by environment variable or file.

**Secrets in a file.** A value in a config file is plain text on disk. Keep such a file out of version control and set its permissions to the owner alone.

**An error about a secret value does not show the value.** That keeps the log safe, and it also means the message cannot say that a given text is not a number. Read the parser's reason in the message and check the source.

## Go

### Tag the fields

Add `secret:"true"` to the field. The config has a database password, an API key with a development default, and a numeric PIN:

<!-- docgen:code file=v2/examples/guides/secrets/main.go symbol=Config -->
```go
type Config struct {
	LogLevel string `name:"log-level" default:"info" description:"log level"`
	DB       DB     `name:"db"`
	API      API    `name:"api"`
}
```
<!-- /docgen:code -->

<!-- docgen:code file=v2/examples/guides/secrets/main.go symbol=DB -->
```go
type DB struct {
	Host     string `name:"host" default:"db.example.com" description:"database host"`
	Password string `name:"password" secret:"true" description:"database password"`
}
```
<!-- /docgen:code -->

<!-- docgen:code file=v2/examples/guides/secrets/main.go symbol=API -->
```go
type API struct {
	Key string `name:"key" secret:"true" default:"dev-only-key" description:"API key"`
	PIN uint16 `name:"pin" secret:"true" description:"four digit PIN"`
}
```
<!-- /docgen:code -->

### Print the config

`PrintConfig` is the call a program makes to log its settings at start-up. The program loads the config, prints it, and then uses the key in code, which it shows by printing its length:

<!-- docgen:code file=v2/examples/guides/secrets/main.go region=run -->
```go
func run(args []string, getenv configulator.Getenv, out io.Writer) error {
	fs := pflag.NewFlagSet("secrets", pflag.ContinueOnError)
	fs.SetOutput(out)
	c := configulator.New(ConfigSchema()).
		WithEnviron(getenv).
		WithEnvironmentVariables(&configulator.EnvironmentVariableOptions{Prefix: "MYAPP_"})
	cpflag.Bind(c, fs, ConfigPFlagHooks(), nil)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, pflag.ErrHelp) {
			return nil
		}
		return err
	}
	cfg, err := c.Load()
	if err != nil {
		return err
	}
	fmt.Fprint(out, cfg.PrintConfig())
	fmt.Fprintf(out, "key length: %d\n", len(cfg.API.Key))
	return nil
}
```
<!-- /docgen:code -->

<!-- docgen:output exec="cd v2/examples/guides/secrets && MYAPP_DB_PASSWORD=hunter2 MYAPP_API_PIN=1234 go run ." -->
```text
log-level = info
db.host = db.example.com
db.password = (redacted)
api.key = (redacted)
api.pin = (redacted)
key length: 12
```
<!-- /docgen:output -->

Every secret prints as `(redacted)`. The default of `api.key` is in use, and `key length` shows that the field holds the real value.

### Flag help leaves out the default

`--api.key` has a default, and the help does not print it. The non-secret fields print theirs:

<!-- docgen:output exec="cd v2/examples/guides/secrets && go run . --help" -->
```text
Usage of secrets:
      --api.key string       API key
      --api.pin string       four digit PIN
      --db.host string       database host (default "db.example.com")
      --db.password string   database password
      --log-level string     log level (default "info")
```
<!-- /docgen:output -->

### Generated documentation

The generated Markdown table marks the field as secret and leaves the default column empty, although `api.key` has one:

<!-- docgen:output exec="cd v2/examples/guides/secrets && go tool configulator -type Config -markdown -env-prefix MYAPP_" -->
```text
# Configuration

| Key           | Type    | Default          | Environment         | Flag            | Description                |
|---------------|---------|------------------|---------------------|-----------------|----------------------------|
| `log-level`   | string  | `info`           | `MYAPP_LOG_LEVEL`   | `--log-level`   | log level                  |
| `db.host`     | string  | `db.example.com` | `MYAPP_DB_HOST`     | `--db.host`     | database host              |
| `db.password` | string  |                  | `MYAPP_DB_PASSWORD` | `--db.password` | database password (secret) |
| `api.key`     | string  |                  | `MYAPP_API_KEY`     | `--api.key`     | API key (secret)           |
| `api.pin`     | integer |                  | `MYAPP_API_PIN`     | `--api.pin`     | four digit PIN (secret)    |
```
<!-- /docgen:output -->

The sample config comments out each secret and writes `(secret)` in place of the value:

<!-- docgen:output exec="cd v2/examples/guides/secrets && go tool configulator -type Config -sample" -->
```text
# Sample configuration
# log level
log-level: "info"
db:
  # database host
  host: "db.example.com"
  # database password
  # password: "(secret)"
api:
  # API key
  # key: "(secret)"
  # four digit PIN
  # pin: "(secret)"
```
<!-- /docgen:output -->

### Go pitfalls

**An error about a secret value.** `MYAPP_API_PIN=12x4` fails to parse. The message names the field and the variable, and the value is `(redacted)`:

<!-- docgen:output exec="cd v2/examples/guides/secrets && MYAPP_API_PIN=12x4 go run . 2>&1 | sed '/^exit status/d'" -->
```text
error: api.pin: cannot parse "(redacted)" from MYAPP_API_PIN: strconv.ParseUint: parsing "(redacted)": invalid syntax
```
<!-- /docgen:output -->

**Formatting the field yourself.** Code that formats `cfg.DB.Password` prints the real value, because `secret:"true"` changes only what the library displays.

### Go reference

- [Struct tags](../reference/go/struct-tags.md) for `secret`, `default` and `description`.
- [Errors](../reference/go/errors.md) for how errors name a field and a source.
- [Layers and precedence](../concepts/layers.md) for the layers that can set a secret.
- [Package configulator](../reference/go/configulator.md) for `PrintConfig`.
- [Require a setting](required-settings.md) for a secret that must be present.
