# structured-logs-tui

Finds out what is in structured logs: which fields hold the time, level and message, what type each field is, and how it can be filtered and sorted. Logs are JSON, one object per line.

## Structure

| Folder | Responsibility | May import |
|---|---|---|
| `internal/logs` | Learns the fields from the lines, and sorts them | No other package of this project |
| `internal/source` | Reads a log from a file, a folder or a pipe | `logs` |
| `cmd/structured-logs-tui` | The command | `source` |

`.golangci.yml` enforces the imports. A new package needs its own rule there.

## Development

`make check` builds, lints and tests. It needs Go and [golangci-lint](https://golangci-lint.run) 2.
