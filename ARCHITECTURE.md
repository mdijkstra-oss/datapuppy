# Architecture

`source` reads lines, and `schema` learns their fields. `tabs` keeps the lines and uses `query` to choose which ones each tab shows. `viewer` turns that into plain data for a screen, and turns keys into calls to `tabs`.

| Folder | Responsibility | May import |
|---|---|---|
| `internal/schema` | Learns the fields from the lines, and sorts them | No other package of this project |
| `internal/query` | Finds the lines that match filters, and helps to type those filters | `schema` |
| `internal/source` | Reads a log from a file, a folder or a pipe | `schema` |
| `internal/tabs` | Keeps several views of one growing log, each with its own filters, sorting and columns | `query`, `schema` |
| `internal/ui/tokens` | Every colour, symbol and duration, by role | No other package of this project |
| `internal/ui/components` | The parts of a screen, such as the table, drawn from plain data | `tokens` |
| `internal/ui/screens` | Whole screens: where the components go and how large they are | `components` |
| `internal/ui/viewer` | Connects the screen to the log and the keys | `screens`, `components`, `tokens`, `tabs`, `query`, `schema` |
| `internal/ui/gallery` | Every part and screen in each of its states | All of the above except `source` |
| `cmd/datapuppy` | The command | `source`, `tabs`, `query`, `viewer` |
| `cmd/gallery` | Shows the gallery | `gallery`, `components` |

`.golangci.yml` enforces the imports. A new package needs its own rule there.
