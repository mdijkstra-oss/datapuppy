# datapuppy

> **datapuppy** /ˈdeɪtəˌpʌpi/ *noun*
>
> 1. a log explorer that runs in your terminal. Takes JSON logs from any file or pipe, with live search, autocomplete, charts and tabs.
> 2. a young data dog. Fetches logs, digs through them, and is not allowed in the cloud.

![Filtering a live log down to its errors, selecting a time range and opening an event](docs/demo.gif)

- Reads a file, a folder of logs or a pipe, and shows new lines as they are written.
- Finds the fields and their types by itself, including which ones hold the time, level and message.
- Suggests fields and values while you type a filter, with the number of matching lines.
- Shows lines and errors over time in a chart, on which you can select a period.
- Has tabs, each with its own filters, sorting and columns.
- Answers the same queries without the screen, for scripts and agents.

## Install

On macOS, with [Homebrew](https://brew.sh):

```sh
brew install --cask mdijkstra-oss/tap/datapuppy
```

On Linux, download the `.deb` or `.rpm` from the [latest release](https://github.com/mdijkstra-oss/datapuppy/releases/latest) and install it:

```sh
sudo apt install ./datapuppy_*.deb   # Debian, Ubuntu
sudo dnf install ./datapuppy_*.rpm   # Fedora
```

On Windows, with winget:

```sh
winget install mdijkstra-oss.datapuppy
```

With [Go](https://go.dev/dl/) 1.26 or later, on any system:

```sh
go install github.com/mdijkstra-oss/datapuppy/cmd/datapuppy@latest
```

## Usage

```sh
datapuppy app.log      # follow a file
datapuppy logs/        # follow all files in a folder
my-app | datapuppy     # read from a pipe
```

The pipe can come from anywhere, such as a container or another machine:

```sh
kubectl logs -f deploy/checkout | datapuppy
docker logs -f checkout 2>&1 | datapuppy
ssh server tail -f /var/log/app.log | datapuppy
```

Logs contain one JSON object per line.

### Filters

Press `/` and type a filter. Any field in the log can be used, and its type decides how it can be compared:

| Type | Comparisons |
|---|---|
| Text | `=` `!=` `~` (contains) `!~` |
| Number, level | `=` `!=` `>` `>=` `<` `<=` |
| Time | `last` `after` `before` |
| List | `has` `!has` |
| True or false | `=` |

A `-` in front excludes what the filter finds. Text without a field is searched for in all of them. Some examples:

```
service=checkout
path~/api/
duration_ms>500
level>=warn
time last 15m
time after 14:30
tags has gift
-region=eu-west
timeout
```

Filters on different fields all have to match. With several values for one field, such as `service=checkout` and `service=search`, one of them is enough.

### In scripts and for agents

With any option, datapuppy prints the answer as one JSON object per line instead of opening the app.

```sh
datapuppy logs/ --fields                                   # which fields there are, with types and common values
datapuppy logs/ -q 'level>=error' -q 'service=checkout'    # the lines that match, newest first
datapuppy logs/ -q timeout --select time,service,message   # only these fields
datapuppy logs/ -q 'level>=error' --count-by service       # {"service":"checkout","lines":110}
datapuppy logs/ -q 'level>=error' --every 5m               # errors per 5 minutes
datapuppy logs/ --sort duration_ms --limit 10              # the 10 slowest requests
```

Filters work as in the app. `time`, `level` and `message` can be used for every log, whatever it calls them. `datapuppy --help` lists all options.

### Keys

| Key | Action |
|---|---|
| `/` | Add a filter |
| `enter` | Open an event, or filter on the selected field |
| `-` | Exclude the selected value |
| `s` | Sort by the selected column or field |
| `h` | Select a time range on the chart |
| `c` | Choose columns, or show or hide the column of the selected field |
| `n` `r` `x` | Open, rename or close a tab |
| `p` | Pause or resume |
| `y` | Copy the event as JSON |
| `esc` | Go back |
| `?` | Show all keys |

The mouse works as well. Click on a line to select it and again to open it, click on a column name to sort, and drag over the chart to select a time range. To select text, hold `shift` while dragging, or `option` in some terminals on macOS.

## Development

```sh
make check             # build, lint and test
go run ./cmd/gallery   # show every part of the UI in each of its states
make bench             # measure speed and memory with a log of 50,000 lines
```

`make check` requires [golangci-lint](https://golangci-lint.run) 2, and `make bench` requires Python 3. Run the gallery with `-help` for its options, and use `make bench LOG=path` for another log.

[ARCHITECTURE.md](ARCHITECTURE.md) describes the packages and which may import which.

## License

[MIT](LICENSE)

Not affiliated with Datadog.

```
                 ________
                < Wroof! >
                 --------
                          \
▄                           \   ▄██▀█▄
█▄                             ▄▒▒█████▀
 ███████████████████████████████▒▒██
 ██▀██▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀██▀██▀
```
