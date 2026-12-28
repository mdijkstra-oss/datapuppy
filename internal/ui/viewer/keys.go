package viewer

import (
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/mdijkstra-oss/datapuppy/internal/ui/components"
	"github.com/mdijkstra-oss/datapuppy/internal/ui/screens"
)

type action func(*Model) tea.Cmd

func do(change func(*Model)) action {
	return func(m *Model) tea.Cmd { change(m); return nil }
}

func (m *Model) key(k tea.KeyPressMsg) tea.Cmd {
	name := k.String()
	isTyping := m.focus == onFilters || m.focus == onColumns || m.focus == onName
	if name == "ctrl+c" || name == "q" && !isTyping {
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
		if name == "esc" || name == "enter" || name == "?" {
			m.back()
		}
	case onDetails:
		return m.detailKey(name)
	case onTable:
		return m.tableKey(name)
	}
	return nil
}

// detailKey leaves what has nothing to do with the event to the table.
func (m *Model) detailKey(name string) tea.Cmd {
	if m.moveField(name) {
		return nil
	}
	if act, ok := detailKeys[name]; ok {
		act(m)
		return nil
	}
	return m.tableKey(name)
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
	"/":         do((*Model).startTyping),
	"?":         do(func(m *Model) { m.goTo(onHelp) }),
	"h":         do((*Model).startBrush),
	"c":         do((*Model).openPicker),
	"n":         do((*Model).newTab),
	"x":         do((*Model).closeTab),
	"r":         do(func(m *Model) { m.goTo(onName); m.newName = m.tabs.Open().Title() }),
	"t":         do(func(m *Model) { m.times = (m.times + 1) % timeStyles }),
	"p":         do((*Model).pause),
	"backspace": do((*Model).removeInTheWay),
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

// goTo remembers where someone was, so that esc can go back to it.
func (m *Model) goTo(to focus) {
	if m.focus == onTable || m.focus == onDetails {
		m.from = m.focus
	}
	m.focus = to
}

func (m *Model) back() {
	m.focus = onTable
	if m.from == onDetails && m.details && len(m.tabs.Open().Places) > 0 {
		m.focus = onDetails
	}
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
	m.focus = onTable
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
	m.tabs.SortBy(m.allColumns()[m.pickedColumn()])
	m.changed()
}

func (m *Model) openLine() {
	if len(m.tabs.Open().Places) > 0 {
		m.details, m.focus, m.field = true, onDetails, 0
		return
	}
	m.removeInTheWay()
}

// removeInTheWay removes the selected filter when nothing matches.
func (m *Model) removeInTheWay() {
	tab := m.tabs.Open()
	if at := m.place().remove; len(tab.Places) == 0 && at < len(tab.Query.Filters) {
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
		m.back()
	case "esc":
		m.back()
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
	switch spot, at := m.screen().At(x, y); spot {
	case screens.OnTab:
		m.leave()
		m.switchTab(at)
	case screens.OnFilters:
		if m.focus != onFilters {
			m.leave()
			m.startTyping()
		}
	case screens.OnRow:
		line := m.tabs.Open().Places[m.place().offset+at]
		m.leave() // this can bring a filter back, and move the lines
		if at := slices.Index(m.tabs.Open().Places, line); at >= 0 {
			m.tabs.Select(at)
		}
	case screens.Nowhere:
	}
}

// leave goes back to the table, and puts back a filter that was being edited.
func (m *Model) leave() {
	was := m.focus
	m.focus = onTable
	switch was {
	case onFilters:
		m.cancel()
	case onChart:
		m.look()
	default:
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
		return []components.Key{{Key: "↑↓", Does: "field"}, {Key: "enter", Does: "filter on it"}, {Key: "space", Does: m.columnHint()}, {Key: "esc", Does: "back"}}
	case onName:
		return []components.Key{{Key: "enter", Does: "save name"}, {Key: "esc", Does: "cancel"}}
	case onHelp:
		return []components.Key{{Key: "esc", Does: "back"}}
	default:
		return m.tableHints()
	}
}

func (m *Model) tableHints() []components.Key {
	pause := "pause"
	if m.tabs.Paused() {
		pause = "resume"
	}
	last := []components.Key{{Key: "n", Does: "new tab"}, {Key: "p", Does: pause}, {Key: "?", Does: "all keys"}}
	if tab := m.tabs.Open(); len(tab.Places) == 0 && len(tab.Query.Filters) > 0 {
		return append([]components.Key{{Key: "↑↓", Does: "pick a filter"}, {Key: "enter", Does: "remove it"}, {Key: "/", Does: "filter"}}, last...)
	}
	return append([]components.Key{{Key: "/", Does: "filter"}, {Key: "s", Does: "sort"}, {Key: "enter", Does: "open"},
		{Key: "h", Does: "time range"}, {Key: "c", Does: "columns"}}, last...)
}

var allKeys = []components.Key{
	{Key: "/", Does: "filter by field, or search any word"},
	{Key: "← in the filter bar", Does: "go to the filters you have"},
	{Key: "-", Does: "exclude"},
	{Key: "backspace", Does: "remove the selected filter"},
	{},
	{Key: "enter", Does: "open an event, or filter on a field"},
	{Key: "space", Does: "show or hide the column of a field"},
	{Key: "s", Does: "sort by the selected column or field"},
	{Key: "esc", Does: "back"},
	{},
	{Key: "↑ ↓  pgup  home", Does: "move through events or fields"},
	{Key: "← →", Does: "select a column"},
	{Key: "h", Does: "select a time range on the chart"},
	{Key: "c", Does: "choose columns"},
	{Key: "t", Does: "clock, relative or full time"},
	{Key: "n  r  x", Does: "new, rename, close tab"},
	{Key: "tab  1-9", Does: "switch tab"},
	{Key: "p", Does: "pause or resume live events"},
	{Key: "y", Does: "copy the event as JSON"},
	{Key: "q", Does: "quit"},
}
