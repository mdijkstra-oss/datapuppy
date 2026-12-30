package viewer

import (
	"slices"

	tea "charm.land/bubbletea/v2"

	"github.com/mdijkstra-oss/datapuppy/internal/ui/components"
	"github.com/mdijkstra-oss/datapuppy/internal/ui/screens"
)

// What someone looks through, such as lines and fields, is first selected by a click,
// and a click on the selected one does the same as enter. A click on something to
// choose from, such as a suggestion, chooses it.

func (m *Model) mouse(msg tea.MouseMsg) tea.Cmd {
	at := msg.Mouse()
	switch msg.(type) {
	case tea.MouseWheelMsg:
		m.turn(at.Button)
	case tea.MouseClickMsg:
		if at.Button != tea.MouseRight && at.Button != tea.MouseMiddle {
			return m.click(m.screen().At(at.X, at.Y))
		}
	case tea.MouseMotionMsg:
		m.drag(at.X)
	case tea.MouseReleaseMsg:
		m.drop()
	}
	return nil
}

func (m *Model) click(hit screens.Hit) tea.Cmd {
	if hit.Spot == screens.OnKey {
		return m.key(pressed(hit.Key))
	}
	if m.focus == onName {
		m.nameKey("enter", "")
	}
	if act, ok := clicks[hit.Spot]; ok {
		act(m, hit.At)
	}
	return nil
}

var clicks = map[screens.Spot]func(m *Model, at int){
	screens.Outside:    func(m *Model, _ int) { m.back() },
	screens.OnState:    func(m *Model, _ int) { m.pause() },
	screens.OnTab:      func(m *Model, at int) { m.leave(); m.switchTab(at) },
	screens.OnFilters:  func(m *Model, _ int) { m.clickFilters() },
	screens.OnPill:     (*Model).clickPill,
	screens.OnOption:   (*Model).clickOption,
	screens.OnChart:    (*Model).clickChart,
	screens.OnHeading:  (*Model).clickHeading,
	screens.OnMore:     (*Model).clickMore,
	screens.OnNewAbove: func(m *Model, _ int) { m.leave(); m.move(-m.tabs.Total()) },
	screens.OnNewBelow: func(m *Model, _ int) { m.leave(); m.move(m.tabs.Total()) },
	screens.OnRow:      (*Model).clickRow,
	screens.OnEmpty:    (*Model).clickEmpty,
	screens.OnField:    (*Model).clickField,
	screens.OnTick:     (*Model).clickTick,
	screens.OnItem:     func(m *Model, at int) { m.picker.selected = at; m.toggleColumn(m.picker.names()[at]) },
}

// pressed is the key with this name in the hints.
func pressed(name string) tea.KeyPressMsg {
	codes := map[string]rune{
		"↑": tea.KeyUp, "↓": tea.KeyDown, "←": tea.KeyLeft, "→": tea.KeyRight,
		"enter": tea.KeyEnter, "esc": tea.KeyEscape, "backspace": tea.KeyBackspace,
	}
	if code, ok := codes[name]; ok {
		return tea.KeyPressMsg{Code: code}
	}
	if name == "space" {
		name = " "
	}
	return tea.KeyPressMsg{Code: []rune(name)[0], Text: name}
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

func (m *Model) clickRow(at int) {
	tab, isLooking := m.tabs.Open(), m.focus == onTable || m.focus == onDetails
	at += m.place().offset
	line, again := tab.Places[at], isLooking && at == tab.Selected
	m.leave() // this can bring a filter back, and move the lines
	if at := slices.Index(m.tabs.Open().Places, line); at >= 0 {
		m.tabs.Select(at)
	}
	if again {
		m.openLine()
	}
}

func (m *Model) clickField(at int) {
	if m.focus == onDetails && m.field == at {
		m.onlyThis()
		return
	}
	m.pickField(at)
}

// clickTick shows or hides the column of a field.
func (m *Model) clickTick(at int) {
	m.pickField(at)
	m.toggleField()
}

func (m *Model) pickField(at int) {
	m.leave()
	m.focus, m.field = onDetails, at
}

// clickEmpty removes a filter when nothing matches.
func (m *Model) clickEmpty(line int) {
	at := components.WayOut{Pills: m.pills()}.At(line)
	if at < 0 {
		return
	}
	m.leave()
	m.place().remove = at
	m.removeInTheWay()
}

func (m *Model) clickHeading(at int) {
	columns, _ := m.visible()
	m.pickColumn(columns[at] - m.pickedColumn())
	m.leave()
	m.sort()
}

// clickMore goes to the nearest column on that side that is out of sight.
func (m *Model) clickMore(side int) {
	columns, _ := m.visible()
	next := columns[messageColumn] + side
	for slices.Contains(columns, next) {
		next += side
	}
	m.pickColumn(next - m.pickedColumn())
}

func (m *Model) clickFilters() {
	if m.focus != onFilters {
		m.leave()
		m.startTyping()
		return
	}
	m.typing.pill, m.typing.closed = -1, false
	m.suggest()
}

func (m *Model) clickPill(at int) {
	if m.focus == onFilters && m.typing.pill == at {
		m.editPill()
		return
	}
	if m.focus == onFilters && m.typing.editing != nil && at >= m.typing.at {
		at++ // the one that is being edited comes back before it
	}
	m.leave()
	m.startTyping()
	m.typing.pill = at
}

func (m *Model) clickOption(at int) {
	m.typing.option, m.typing.err = at, ""
	m.accept()
	m.fillDropdown()
}

// clickChart starts a period, which goes on for as long as the button is down.
func (m *Model) clickChart(at int) {
	if m.focus != onChart {
		m.leave()
		m.startBrush()
	}
	if m.focus == onChart {
		at = min(at, len(m.parts)-1)
		m.brush = brush{from: at, to: at, dragging: true}
	}
}

func (m *Model) drag(x int) {
	if m.brush.dragging && m.focus == onChart {
		m.brush.to = m.screen().ChartAt(x)
		m.brush.anchored = m.brush.anchored || m.brush.to != m.brush.from
	}
}

// drop filters on the period. After a click there is none yet, and it can still be
// selected with the keys.
func (m *Model) drop() {
	isDone := m.brush.dragging && m.focus == onChart && m.brush.from != m.brush.to
	m.brush.dragging = false
	if isDone {
		m.zoom()
	}
}
