package viewer

import (
	"strings"

	tea "charm.land/bubbletea/v2"

	"structured-logs-tui/internal/ui/components"
)

type action func(*Model) tea.Cmd

func do(change func(*Model)) action {
	return func(m *Model) tea.Cmd { change(m); return nil }
}

func (m *Model) key(k tea.KeyPressMsg) tea.Cmd {
	name := k.String()
	if name == "ctrl+c" {
		return tea.Quit
	}
	switch m.focus {
	case onFilters:
		m.typingKey(name, k.Key().Text)
	case onChart:
		m.chartKey(name)
	case onColumns:
		m.pickerKey(name, k.Key().Text)
	case onName:
		m.nameKey(name, k.Key().Text)
	case onHelp:
		m.focus = onTable
	case onDetails:
		if act, ok := detailKeys[name]; ok {
			act(m)
			return nil
		}
		return m.tableKey(name)
	case onTable:
		return m.tableKey(name)
	}
	return nil
}

func (m *Model) tableKey(name string) tea.Cmd {
	if act, ok := tableKeys[name]; ok {
		return act(m)
	}
	if len(name) == 1 && name[0] >= '1' && name[0] <= '9' {
		m.openTab(int(name[0] - '1'))
	}
	return nil
}

var tableKeys = map[string]action{
	"q":         func(*Model) tea.Cmd { return tea.Quit },
	"/":         do((*Model).startTyping),
	"?":         do(func(m *Model) { m.focus = onHelp }),
	"h":         do((*Model).startBrush),
	"c":         do((*Model).openPicker),
	"n":         do((*Model).newTab),
	"x":         do((*Model).closeTab),
	"r":         do(func(m *Model) { m.focus, m.newName = onName, m.tabs.Open().Title() }),
	"t":         do(func(m *Model) { m.times = (m.times + 1) % timeStyles }),
	"space":     do((*Model).pause),
	"tab":       do(func(m *Model) { m.switchTab(m.tabs.OpenAt() + 1) }),
	"shift+tab": do(func(m *Model) { m.switchTab(m.tabs.OpenAt() - 1) }),
	"up":        do(func(m *Model) { m.move(-1) }),
	"k":         do(func(m *Model) { m.move(-1) }),
	"down":      do(func(m *Model) { m.move(1) }),
	"j":         do(func(m *Model) { m.move(1) }),
	"pgup":      do(func(m *Model) { m.move(-m.page()) }),
	"ctrl+u":    do(func(m *Model) { m.move(-m.page()) }),
	"pgdown":    do(func(m *Model) { m.move(m.page()) }),
	"ctrl+d":    do(func(m *Model) { m.move(m.page()) }),
	"home":      do(func(m *Model) { m.move(-m.tabs.Total()) }),
	"g":         do(func(m *Model) { m.move(-m.tabs.Total()) }),
	"end":       do(func(m *Model) { m.move(m.tabs.Total()) }),
	"G":         do(func(m *Model) { m.move(m.tabs.Total()) }),
	"left":      do(func(m *Model) { m.pickColumn(-1) }),
	"right":     do(func(m *Model) { m.pickColumn(1) }),
	"s":         do((*Model).sort),
	"y":         (*Model).copyLine,
	"esc":       do(func(m *Model) { m.details = false }),
	"enter":     do((*Model).openLine),
}

func (m *Model) openTab(i int) {
	if i < len(m.tabs.All()) {
		m.switchTab(i)
	}
}

func (m *Model) switchTab(i int) {
	m.tabs.Switch(i)
	m.field = 0
	m.look()
}

func (m *Model) newTab() {
	m.tabs.Create()
	m.changed()
	m.startTyping()
}

func (m *Model) closeTab() {
	closed := m.tabs.Open()
	if !m.tabs.Close() {
		m.say("This is the last tab")
		return
	}
	delete(m.places, closed)
	delete(m.motion.lit, closed)
	m.look()
}

func (m *Model) pause() {
	if m.tabs.Paused() {
		m.motion.arrived(m.tabs.Total(), false, m.now)
	}
	m.keepingPlace(m.tabs.Pause)
	m.look()
}

func (m *Model) move(by int) {
	tab := m.tabs.Open()
	if len(tab.Places) == 0 {
		m.place().remove = max(0, min(len(tab.Query.Filters)-1, m.place().remove+by))
	}
	m.tabs.Select(tab.Selected + by)
}

func (m *Model) sort() {
	m.tabs.SortBy(m.allColumns()[m.place().column])
	m.changed()
}

func (m *Model) openLine() {
	tab := m.tabs.Open()
	if len(tab.Places) > 0 {
		m.details, m.focus, m.field = true, onDetails, 0
	} else if at := m.place().remove; at < len(tab.Query.Filters) {
		m.tabs.RemoveFilter(at)
		m.place().remove = 0
		m.changed()
	}
}

func (m *Model) copyLine() tea.Cmd {
	text := m.tabs.Text()
	if text == "" {
		return nil
	}
	m.say("Copied the line")
	return tea.SetClipboard(text)
}

func (m *Model) nameKey(name, text string) {
	const longest = 24
	switch name {
	case "enter":
		m.tabs.Rename(strings.TrimSpace(m.newName))
		m.focus = onTable
	case "esc":
		m.focus = onTable
	case "backspace":
		m.newName = withoutLast(m.newName)
	case "ctrl+u":
		m.newName = ""
	default:
		if len([]rune(m.newName)) < longest {
			m.newName += text
		}
	}
}

func withoutLast(text string) string {
	letters := []rune(text)
	return string(letters[:max(0, len(letters)-1)])
}

func (m *Model) wheel(button tea.MouseButton) {
	const lines = 3
	switch button {
	case tea.MouseWheelUp:
		m.move(-lines)
	case tea.MouseWheelDown:
		m.move(lines)
	default:
	}
}

func (m *Model) click(x, y int) {
	if m.focus == onColumns || m.focus == onHelp || m.focus == onName {
		return
	}
	x -= margin
	firstRow := m.tableY() + 1
	switch {
	case y == tabsY:
		if at := m.tabBar().At(x); at >= 0 {
			m.focus = onTable
			m.switchTab(at)
		}
	case y >= filtersY && y < m.chartY():
		if m.focus != onFilters {
			m.startTyping()
		}
	case y >= firstRow && y < firstRow+m.page() && x < m.tableWidth():
		if at := m.place().offset + y - firstRow; at < len(m.tabs.Open().Places) {
			m.focus = onTable
			m.tabs.Select(at)
		}
	}
}

// hints are the keys that work now.
func (m *Model) hints() []components.Key {
	switch m.focus {
	case onFilters:
		return m.typingHints()
	case onChart:
		space := "start range"
		if m.brush.anchored {
			space = "reset range"
		}
		return []components.Key{{Key: "←→", Does: "move"}, {Key: "space", Does: space}, {Key: "enter", Does: "filter to this time"}, {Key: "esc", Does: "back"}}
	case onDetails:
		return m.detailHints()
	case onColumns:
		return []components.Key{{Key: "↑↓", Does: "move"}, {Key: "space", Does: "show or hide"}, {Key: "enter", Does: "done"}}
	case onName:
		return []components.Key{{Key: "enter", Does: "save name"}, {Key: "esc", Does: "cancel"}}
	case onHelp:
		return []components.Key{{Key: "any key", Does: "close"}}
	default:
		return m.tableHints()
	}
}

func (m *Model) tableHints() []components.Key {
	pause := "pause"
	if m.tabs.Paused() {
		pause = "resume"
	}
	last := []components.Key{{Key: "n", Does: "new tab"}, {Key: "space", Does: pause}, {Key: "?", Does: "all keys"}}
	if tab := m.tabs.Open(); len(tab.Places) == 0 && len(tab.Query.Filters) > 0 {
		return append([]components.Key{{Key: "↑↓", Does: "pick a filter"}, {Key: "enter", Does: "remove it"}, {Key: "/", Does: "filter"}}, last...)
	}
	return append([]components.Key{{Key: "/", Does: "filter"}, {Key: "s", Does: "sort"}, {Key: "enter", Does: "open"},
		{Key: "h", Does: "time range"}, {Key: "c", Does: "columns"}}, last...)
}

var allKeys = []components.Key{
	{Key: "/", Does: "filter by field, or search any word"},
	{Key: "← in the filter bar", Does: "edit, exclude or remove a pill"},
	{Key: "-", Does: "start a filter with it to exclude"},
	{},
	{Key: "n  r  x", Does: "new, rename, close tab"},
	{Key: "tab  1-9", Does: "switch tab"},
	{},
	{Key: "↑ ↓", Does: "move through events"},
	{Key: "← →  then  s", Does: "pick a column, then sort by it"},
	{Key: "enter", Does: "open the event"},
	{Key: "h", Does: "select a time range on the chart"},
	{Key: "c", Does: "choose columns"},
	{Key: "t", Does: "clock, relative or full time"},
	{Key: "space", Does: "pause or resume live events"},
	{Key: "y", Does: "copy the event as JSON"},
	{Key: "q", Does: "quit"},
}
