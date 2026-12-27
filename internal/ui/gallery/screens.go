package gallery

import (
	_ "embed"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"structured-logs-tui/internal/query"
	"structured-logs-tui/internal/schema"
	"structured-logs-tui/internal/tabs"
	"structured-logs-tui/internal/ui/components"
	"structured-logs-tui/internal/ui/viewer"
)

var (
	//go:embed testdata/events.jsonl
	events string
	//go:embed testdata/live.jsonl
	live string
)

// settle is how long it takes until nothing moves.
const settle = 3 * time.Second

type size struct{ width, height int }

var (
	large = size{150, 42}
	small = size{80, 28}
)

// screens get there like a user would. In the steps, "type:abc" types text,
// "live:3" lets three lines arrive, and anything else is a key.
func screens() []components.Preview {
	filters := []string{"type:/age>=30", "enter", "type:service=ch", "enter", "type:-region=eu", "enter", "type:level>=warn", "enter"}
	and := func(steps []string, more ...string) []string { return slices.Concat(steps, more) }
	period := slices.Concat([]string{"h"}, slices.Repeat([]string{"left"}, 46), []string{"space"}, slices.Repeat([]string{"left"}, 9))
	return []components.Preview{
		screen("list", "Everything, following new events", large),
		screen("live", "New events arrived: dots and counts on the other tabs", large, "live:12"),
		screen("scrolled", "New events while scrolled down: the place is kept, with a badge", large, "down", "down", "down", "live:4"),
		screen("paused", "Paused: events wait and are counted", large, "space", "live:5"),
		screen("field", "Picking a field", large, "type:/a"),
		screen("operator", "Picking an operator, by type of field", large, "type:/age", "enter"),
		screen("number", "Picking a number, with its range and spread", large, "type:/age>=3"),
		screen("value", "Picking a value, with counts and matches before accepting", large, "type:/age>=30", "enter", "type:service=ch"),
		screen("wrong-value", "A value that does not fit the field", large, "type:/age>abc", "enter"),
		screen("word", "Typing a word that is not a field", large, "type:/timeout"),
		screen("word-found", "Searching a word, marked in the message", large, "type:/timeout", "enter", "enter"),
		screen("pills", "Several filters, one excluding", large, and(filters, "enter")...),
		screen("pill-selected", "Stepping into the pills", large, and(filters, "left", "left")...),
		screen("nothing", "Nothing found, with a way out", large, "type:/zebra", "enter", "enter"),
		screen("sorted", "Sorted by a column", large, "right", "right", "right", "right", "right", "s"),
		screen("errors", "The errors tab", large, "2"),
		screen("event", "An event opened", large, "2", "down", "down", "enter", "down", "down"),
		screen("chart-range", "Selecting a time range", large, period...),
		screen("chart-zoomed", "Filtered to that range", large, and(period, "enter")...),
		screen("columns", "Choosing columns", large, "c", "down", "down", "down", "space"),
		screen("relative-time", "Relative time", large, "t"),
		screen("full-time", "Full time", large, "t", "t"),
		screen("new-tab", "A new tab, ready to filter", large, "n"),
		screen("rename-tab", "Renaming a tab", large, "r", "type: today"),
		screen("keys", "All keys", large, "?"),
		screen("small-list", "The list in a small window", small),
		screen("small-pills", "Filters wrap over two lines", small, and(filters, "enter")...),
		screen("small-event", "An event takes the whole width", small, "2", "enter"),
		{Name: "screen/too-small", Shows: "A window without enough room", Draw: func() string { return newPlayer(size{50, 12}).view() }},
		{Name: "screen/waiting", Shows: "A log without lines yet", Draw: func() string { return newPlayer(small).view() }},
		{Name: "screen/stopped", Shows: "Reading failed", Draw: func() string {
			p := newPlayer(small)
			p.send(viewer.EndedMsg{Err: errors.New("permission denied")})
			return p.view()
		}},
		{Name: "screen/messy", Shows: "Long and multi-line messages, no level, nested and mixed values", Draw: func() string {
			p := newPlayer(large)
			p.arrive(true, messy...)
			p.wait()
			p.play("down", "enter")
			return p.view()
		}},
	}
}

var messy = []string{
	`{"ts":"2026-12-27T16:58:00Z","severity":"INFO","msg":"` + strings.Repeat("a very long message ", 15) + `","http":{"status":200,"took_ms":12.5}}`,
	`{"ts":"2026-12-27T16:58:01Z","severity":"CRITICAL","msg":"panic: no stock\n` + strings.Repeat(`at main.reserve(order.go:31)\n`, 9) + `end","http":{"status":"none"},"tags":["eu","new"]}`,
	`{"ts":"2026-12-27T16:58:02Z","msg":"no level here","http":{"status":404,"took_ms":3}}`,
}

func screen(name, shows string, window size, steps ...string) components.Preview {
	return components.Preview{Name: "screen/" + name, Shows: shows, Draw: func() string {
		p := newPlayer(window)
		p.arrive(true, slices.Collect(strings.Lines(events))...)
		p.play("n", "type:level=error", "enter", "enter",
			"n", "type:service=checkout", "enter", "type:duration_ms>=1000", "enter", "enter",
			"r", "ctrl+u", "type:Slow checkout", "enter", "1")
		p.wait()
		p.now = p.now.Add(-settle)
		p.play(steps...)
		p.wait()
		return p.view()
	}}
}

// player uses the real screen with a clock that stands still.
type player struct {
	model  tea.Model
	schema *schema.Schema
	now    time.Time
	live   []string
}

func newPlayer(window size) *player {
	p := &player{schema: schema.New(), now: time.Date(2026, 12, 27, 17, 0, 0, 0, time.UTC), live: slices.Collect(strings.Lines(live))}
	p.model = viewer.New("api-server.jsonl", func() time.Time { return p.now })
	p.send(tea.WindowSizeMsg{Width: window.width, Height: window.height})
	return p
}

func (p *player) view() string { return p.model.View().Content }

func (p *player) send(msg tea.Msg) { p.model, _ = p.model.Update(msg) }

// wait lets everything stop moving.
func (p *player) wait() {
	const frames = 90
	p.now = p.now.Add(settle)
	for range frames {
		p.send(viewer.FrameMsg{})
	}
}

func (p *player) arrive(old bool, lines ...string) {
	a := tabs.Arrival{Old: old}
	for _, line := range lines {
		if record, ok := p.schema.File("api-server.jsonl").Add([]byte(line)); ok {
			a.Lines = append(a.Lines, query.Line{File: "api-server.jsonl", Record: record})
			a.Texts = append(a.Texts, line)
		}
	}
	const top = 10
	a.Summary, a.Layout = p.schema.Summary(top), p.schema.Layout()
	p.send(viewer.ArrivedMsg{Arrival: a})
}

func (p *player) play(steps ...string) {
	for _, step := range steps {
		var count int
		if _, err := fmt.Sscanf(step, "live:%d", &count); err == nil {
			for _, line := range p.live[:count] {
				p.now = p.now.Add(time.Second)
				p.arrive(false, line)
			}
			p.live = p.live[count:]
			continue
		}
		if text, ok := strings.CutPrefix(step, "type:"); ok {
			for _, letter := range text {
				p.send(tea.KeyPressMsg{Code: letter, Text: string(letter)})
			}
			continue
		}
		p.send(key(step))
	}
}

func key(name string) tea.KeyPressMsg {
	codes := map[string]rune{
		"up": tea.KeyUp, "down": tea.KeyDown, "left": tea.KeyLeft, "right": tea.KeyRight,
		"enter": tea.KeyEnter, "esc": tea.KeyEscape, "backspace": tea.KeyBackspace,
	}
	switch {
	case codes[name] != 0:
		return tea.KeyPressMsg{Code: codes[name]}
	case name == "space":
		return tea.KeyPressMsg{Code: ' ', Text: " "}
	case name == "ctrl+u":
		return tea.KeyPressMsg{Code: 'u', Mod: tea.ModCtrl}
	}
	return tea.KeyPressMsg{Code: []rune(name)[0], Text: name}
}
