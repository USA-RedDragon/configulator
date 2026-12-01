# Generated Markdown table

The table that `-markdown` prints, and the markers that `-markdown-file` fills.

## Columns

| Column | Content |
|---|---|
| Key | The dotted key, as in a file |
| Type | `string`, `integer`, `boolean` and other kinds of the field |
| Default | The `default` tag, in backticks, or empty. Empty for a secret |
| Environment | The variable name, with the prefix and separator you pass |
| Flag | `--name`, with the shorthand first when the field has one |
| Description | The `description` tag, then `(required)` and `(secret)` for those tags |

This is the table of the example config of the repository:

<!-- docgen:configulator pkg=internal/exampleconfig type=Config env=MYAPP_ -->
| Key         | Type    | Default     | Environment       | Flag          | Description                      |
|-------------|---------|-------------|-------------------|---------------|----------------------------------|
| `log-level` | string  | `info`      | `MYAPP_LOG_LEVEL` | `--log-level` | log level                        |
| `timeout`   | string  | `30s`       | `MYAPP_TIMEOUT`   | `--timeout`   | request timeout                  |
| `http.host` | string  | `localhost` | `MYAPP_HTTP_HOST` | `--http.host` | listen address                   |
| `http.port` | integer | `8080`      | `MYAPP_HTTP_PORT` | `--http.port` | listen port                      |
| `db.url`    | string  |             | `MYAPP_DB_URL`    | `--db.url`    | database URL (required) (secret) |
<!-- /docgen:configulator -->

## Markers in a file

`-markdown-file` replaces what is between these two lines, and leaves the rest of the file as it is:

```text
<!-- configulator:begin -->
<!-- configulator:end -->
```

If the file has no markers, the command fails and names the file. Run it with `-check` to find out whether the table is current.

## Names in the table

The names follow the options that you pass: `-env-prefix`, `-env-separator`, default `_`, and `-flag-separator`, default `.`. Pass the same values that the program uses. See [Generate docs and a sample config](../../guides/generate-docs.md).
