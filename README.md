# datapuppy

A terminal viewer for structured logs. Follow JSON logs live, filter on any field, and zoom in on the moment things went wrong.

![Filtering a live log down to its errors, selecting a time range and opening an event](docs/demo.gif)

- **Works with any JSON log.** Fields, their types, and which ones hold the time, level and message are detected from the log itself.
- **Filters with suggestions.** Fields and values are suggested as you type, with the number of matching lines.
- **Timeline.** A chart shows when lines and errors occurred. Select a part of it to filter on that period.
- **Tabs.** Each tab has its own filters, sorting and columns, and shows how many new lines arrived.
- **Several files at once.** Open a folder to see its logs as one, even when each file names its fields differently.

## Install

Requires [Go](https://go.dev/dl/) 1.26 or later. In a clone of this repository:

```sh
go install ./cmd/datapuppy
```

## Usage

```sh
datapuppy app.log      # follow a file
datapuppy logs/        # follow all files in a folder
my-app | datapuppy     # read from a pipe
```

Logs contain one JSON object per line.

### Filters

Press `/` and type a filter. Lines have to match all filters of the tab.

| Filter | Finds |
|---|---|
| `timeout` | Lines with this text in any field |
| `service=checkout` | An exact value |
| `service~check` | A value that contains this text |
| `status>=500` | Numbers, with `=` `!=` `>` `>=` `<` `<=` |
| `level>=warn` | This level and more severe ones |
| `tags has gift` | A list with this item |
| `time last 15m` | Recent lines, also `time after 14:30` and `time before 14:30` |
| `-service=checkout` | The opposite of any of these, except `time last` |

### Keys

| Key | Action |
|---|---|
| `/` | Add a filter |
| `enter` | Open an event, or filter on the selected field |
| `space` | Show or hide the column of the selected field |
| `-` | Exclude the selected value |
| `s` | Sort by the selected column or field |
| `h` | Select a time range on the chart |
| `c` | Choose columns |
| `n` `r` `x` | Open, rename or close a tab |
| `p` | Pause or resume |
| `y` | Copy the event as JSON |
| `esc` | Go back |
| `?` | Show all keys |

## Development

```sh
make check             # build, lint and test
go run ./cmd/gallery   # show every part of the UI in each of its states
```

`make check` requires [golangci-lint](https://golangci-lint.run) 2. Run the gallery with `-help` for its options.

[ARCHITECTURE.md](ARCHITECTURE.md) describes the packages and which may import which.

## License

[MIT](LICENSE)
