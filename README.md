# structured-logs-tui

Finds out what is in structured logs: which fields hold the time, level and message, what type each field is, and how it can be filtered and sorted. Logs are JSON, one object per line.

The code is in `internal/logs`.

## Development

`make check` builds, lints and tests. It needs Go and [golangci-lint](https://golangci-lint.run) 2.
