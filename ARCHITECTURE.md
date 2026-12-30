# Architecture

datapuppy is a series of steps that each turn data into other data. The last step draws a screen or prints JSON, and none of the steps before it know which.

## From log to answer

```mermaid
flowchart LR
    text[/"Log text"/] -->|parse| records["Records"]
    records -->|learn| fields["Fields<br>and types"]
    typed[/"Query<br>level>=warn"/] -->|read| filters["Filters"]
    fields --> filters
    records --> find(("Match<br>and sort"))
    filters --> find
    find --> lines["Lines to show"]
    lines --> screen[/"Screen"/]
    lines --> json[/"JSON"/]
```

| Step | From | To | Package |
|---|---|---|---|
| Read | A file, a folder or a pipe | Lines of text, as they are written | `source` |
| Parse | `{"level":"warn","http":{"status":504}}` | A record: `level` is `warn`, `http.status` is `504` | `schema` |
| Learn | All records so far | The fields, their types, and which ones hold the time, level and message | `schema` |
| Read the query | `level>=warn`, and the fields | A filter: field, comparison and value | `query` |
| Match and sort | Records and filters | The lines to show, in order | `query` |
| Draw | Lines to show | The screen | `ui` |
| Print | Lines to show | Those lines, only some of their fields, or counts, as JSON | `report` |

- The query is text, and it does not matter where it comes from. In the app it is typed in the filter bar, and on the command line it is an option.
- The type of a field decides how a typed filter is read and compared. A type can change while a log grows, so the fields are passed on again with every update.
- A record is the text of its line and where in it each value starts. A value is read from the text when it is needed, and lines with the same fields share their names.
- `tabs` keeps all records in memory, with the filters, sorting and columns of each tab. When something changes, it does the last steps again for the open tab.

## Reading logs

`source` polls the size and modification time of each file every 200 ms, and reads the files that changed.

Lines are deduplicated by content. `source` stores a hash of each line and of each 200 KB block. When a file changes, a binary search finds the first block it hasn't seen, and reading starts there. Renamed, copied and truncated files need no special handling, and a line that appears in several files is shown once.

## Packages

An arrow means "may import". `.golangci.yml` enforces this, and a new package needs its own rule there.

```mermaid
flowchart LR
    cmd[cmd/datapuppy] --> viewer[ui/viewer]
    viewer --> screens[ui/screens] --> components[ui/components] --> tokens[ui/tokens]
    viewer --> tabs --> query --> schema
    cmd --> report --> query
    cmd --> source --> schema
```

A package may also import what is further down the same line, except that `screens` gets its colours only through `components`. `source` and `tabs` don't know each other: `cmd/datapuppy` passes the updates on.

| Package | Responsibility |
|---|---|
| `schema` | Reads lines into records, and learns their fields, types and roles |
| `query` | Reads typed filters, suggests how to go on, and finds and sorts lines |
| `source` | Follows a file, a folder or a pipe |
| `tabs` | The tabs, each with its filters, sorting, columns and selected line |
| `report` | Answers a question about a log in lines of JSON |
| `ui/tokens` | Every colour, symbol and duration, named by role |
| `ui/components` | Parts of a screen, such as the table and the filter bar |
| `ui/screens` | Where the components go, and how much room each gets |
| `ui/viewer` | Keys, mouse and focus, and the data for the screen |
| `ui/gallery` | Shows every component and screen in each of its states |

## Where a change goes

| Change | Place |
|---|---|
| Recognise another name for the time, level or message | `schema/roles.go` |
| Add a comparison, or change what matches | `query` |
| Read logs from somewhere else | `source` |
| Add an option to the command line | `report`, and `cmd/datapuppy/print.go` |
| Change a colour, for light or dark | `ui/tokens` |
| Change how a part looks | Its file in `ui/components`, with its previews at the bottom |
| Add or change a key | `ui/viewer/keys.go` |
| Make something clickable | `ui/screens/spots.go` for where it is, and `ui/viewer/mouse.go` for what it does |

Only `tokens` and `components` may use Lip Gloss, the styling library. A colour or a border anywhere else fails `make lint`.

## The gallery

`go run ./cmd/gallery` draws every component and screen in each of its states, with fixed data and a fixed clock. The previews are listed in the file of the component itself:

```go
func pillPreviews() []Preview
```

Names that start with `app/` run the real app with a sample log and press keys in it.
