# structured-logs-tui

Shows structured logs in the terminal while they are written, to filter, sort and look through them. Logs are JSON, one object per line. It finds out by itself which fields hold the time, level and message.

    go run ./cmd/structured-logs-tui app.log   # or a folder
    my-app | go run ./cmd/structured-logs-tui

Press `?` for all keys.

## Structure

| Folder | Responsibility | May import |
|---|---|---|
| `internal/schema` | Learns the fields from the lines, and sorts them | No other package of this project |
| `internal/query` | Finds the lines that match filters, and helps to type those filters | `schema` |
| `internal/source` | Reads a log from a file, a folder or a pipe | `schema` |
| `internal/tabs` | Keeps several views of one growing log, each with its own filters, sorting and columns | `query`, `schema` |
| `internal/ui/tokens` | Every colour, symbol and duration, by role | No other package of this project |
| `internal/ui/components` | The parts of a screen, such as the table. They get plain data | `tokens` |
| `internal/ui/screens` | Whole screens: where the components go and how large they are. They get plain data too | `components` |
| `internal/ui/viewer` | Connects the screen to the log and the keys | `screens`, `components`, `tokens`, `tabs`, `query`, `schema` |
| `internal/ui/gallery` | Every part and screen in each of its states | All of the above except `source` |
| `cmd/structured-logs-tui` | The command | `source`, `tabs`, `query`, `viewer` |
| `cmd/gallery` | Shows the gallery | `gallery`, `components` |

`.golangci.yml` enforces the imports. A new package needs its own rule there.

## Development

`make check` builds, lints and tests. It needs Go and [golangci-lint](https://golangci-lint.run) 2.

`go run ./cmd/gallery` shows every component and screen in each of its states, which are at the bottom of its file. Add a name such as `table/` to see only those, `-list` for the names, `-light` for the colours of a light terminal, or `-out <folder>` to save them as files.
