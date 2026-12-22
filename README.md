# echo-kit

Process health checks for Echo v5 and structured file logging with slog and lumberjack.

```go
package example

import (
    "github.com/bytelean/echo-kit/health"
    "github.com/bytelean/echo-kit/logging"
    "github.com/labstack/echo/v5"
)

// register configures logging and the process health route.
func register(e *echo.Echo, version string) (func() error, error) {
    logger, closeLog, err := logging.New(logging.Config{
        Enabled:       true,
        Path:          "logs/app.log",
        Level:         "info",
        RetentionDays: 30,
    })
    if err != nil {
        return nil, err
    }
    e.Logger = logger
    e.GET("/health", health.New("example", version).Handler)
    return closeLog, nil
}
```

Call the returned close function after the server shuts down.

- `Enabled` controls log output. When false, the logger discards messages and creates no file.
- `Path` is the log file path and is required when logging is enabled.
- `Level` is the minimum slog level. An empty value defaults to INFO.
- `RetentionDays` applies to rotated files. Zero disables age-based cleanup. Lumberjack rotates files at its default size limit of 100 MB.

`/health` reports the process name, PID, version, CPU usage, resident memory, and start time. Samples are cached for two seconds. Pass the application version to `health.New`. An empty version defaults to `dev`.
