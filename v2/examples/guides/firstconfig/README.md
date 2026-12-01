# firstconfig

## Configuration

<!-- configulator:begin -->

| Key         | Type    | Default     | Environment       | Flag                | Description                           |
|-------------|---------|-------------|-------------------|---------------------|---------------------------------------|
| `log-level` | string  | `info`      | `MYAPP_LOG_LEVEL` | `--log-level`       | log level: debug, info, warn or error |
| `timeout`   | string  | `30s`       | `MYAPP_TIMEOUT`   | `--timeout`         | request timeout                       |
| `http.host` | string  | `localhost` | `MYAPP_HTTP_HOST` | `--http.host`       | listen address                        |
| `http.port` | integer | `8080`      | `MYAPP_HTTP_PORT` | `-p`, `--http.port` | listen port                           |
| `db.url`    | string  |             | `MYAPP_DB_URL`    | `--db.url`          | database URL (required) (secret)      |

<!-- configulator:end -->
