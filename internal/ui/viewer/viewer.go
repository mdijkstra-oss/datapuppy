// Package viewer is the screen to look through a log. It keeps only what belongs
// to the screen, such as the focus and what is being typed.
package viewer

import (
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/mdijkstra-oss/datapuppy/internal/query"
	"github.com/mdijkstra-oss/datapuppy/internal/schema"
	"github.com/mdijkstra-oss/datapuppy/internal/tabs"
	"github.com/mdijkstra-oss/datapuppy/internal/ui/components"
	"github.com/mdijkstra-oss/datapuppy/internal/ui/tokens"
)

type focus int

const (
	onTable focus = iota
	onFilters
	onChart
	onDetails
	onColumns
	onName
	onHelp
)

// Model is the state of the screen, for Bubble Tea.
type Model struct {
	name  string // of the log
	clock func() time.Time
	now   time.Time
	tabs  *tabs.Tabs

	width, height   int
	focus           focus
	from            focus // the table or an event, to go back to
	places          map[*tabs.Tab]*place
	parts           []query.Part // the chart
	without         []int        // lines without each filter, if nothing matches
	stale           bool         // lines came in that are not shown yet
	shown           int          // how many lines there were at the last refresh
	refreshed       time.Time
	knowsBackground bool
	refreshTook     time.Duration

	typing   typing
	counting counting
	brush    brush
	picker   picker
	details  bool
	field    int // selected in the details
	newName  string
	times    timeStyle

	wheel    wheel
	drawn    *tea.View // the last one, nil if something changed since
	motion   motion
	ended    bool
	failed   error
	cantRead []string // files, each with the reason
}

// place is where someone is in a tab.
type place struct {
	offset int    // the first row on the screen
	column string // picked, empty for one of the fixed ones
	fixed  int    // which of those
	first  int    // the first column shown after the time and level
	remove int    // the selected filter when nothing matches
}

// ArrivedMsg says that lines came in, and EndedMsg that no more will come.
type (
	ArrivedMsg struct{ Arrival tabs.Arrival }
	EndedMsg   struct{ Err error }
	FrameMsg   struct{} // the next frame of what moves
)

func New(name string, clock func() time.Time) *Model {
	now := clock()
	return &Model{
		name: name, clock: clock, now: now, tabs: tabs.New(now),
		places: map[*tabs.Tab]*place{}, typing: typing{pill: -1, option: -1},
	}
}

// Init asks whether the terminal is light or dark. Without an answer it is dark.
func (m *Model) Init() tea.Cmd { return tea.RequestBackgroundColor }

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.wheelLater(msg) {
		return m, nil
	}
	m.drawn = nil
	return m, m.update(msg)
}

func (m *Model) update(msg tea.Msg) tea.Cmd {
	m.now = m.clock()
	m.tabs.SetNow(m.now)
	m.catchUp()
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.refresh()
	case ArrivedMsg:
		m.arrive(msg.Arrival)
	case EndedMsg:
		m.ended, m.failed = true, msg.Err
		m.refresh()
	case tea.BackgroundColorMsg:
		m.knowsBackground = true
		tokens.UseLight(!msg.IsDark())
	case FrameMsg:
		m.motion.running = false
	case countedMsg:
		m.counted(msg)
	default:
		cmd = m.input(msg)
	}
	m.settle()
	return tea.Batch(cmd, m.count(), m.nextFrame())
}

// settle brings the rest of the screen in line with what changed.
func (m *Model) settle() {
	m.refreshIfDue()
	m.scroll()
	m.keepField()
}

func (m *Model) input(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.PasteMsg:
		if m.focus == onFilters {
			m.typeText(msg.Content)
		}
	case tea.MouseWheelMsg:
		m.turn(msg.Button)
	case tea.MouseClickMsg:
		m.click(msg.X, msg.Y)
	case tea.KeyPressMsg:
		return m.key(msg)
	}
	return nil
}

func (m *Model) arrive(a tabs.Arrival) {
	m.cantRead = a.CantRead
	if len(a.Lines) == 0 {
		return
	}
	if a.Old && !m.tabs.Paused() {
		m.motion.lastOld = m.now
	}
	m.tabs.Add(a)
	m.stale = m.stale || !m.tabs.Paused()
}

// refreshIfDue keeps the screen quick for a very large log, by using at most a
// small part of the time for finding lines again.
func (m *Model) refreshIfDue() {
	const partOfTime = 10
	isFirst := m.shown == 0
	if m.stale && (isFirst || m.now.Sub(m.refreshed) >= m.refreshTook*partOfTime) {
		m.refresh()
	}
}

func (m *Model) refresh() {
	started := time.Now()
	m.keepingPlace(m.tabs.Refresh)
	m.look()
	m.shown = m.tabs.Total()
	m.stale, m.refreshed, m.refreshTook = false, m.now, time.Since(started)
}

// keepingPlace leaves the selected line where it is on the screen.
func (m *Model) keepingPlace(change func()) {
	tab := m.tabs.Open()
	before := tab.Selected
	change()
	if m.tabs.Open() == tab {
		m.place().offset += tab.Selected - before
	}
}

// look works out what is slow to know, so that drawing stays quick.
func (m *Model) look() {
	if len(m.tabs.Open().Places) == 0 && m.focus == onDetails {
		m.focus = onTable // the event that was open is not here
	}
	// While someone selects a period, the chart stays as it is.
	if width := m.layout().Width; m.focus != onChart || len(m.parts) != width {
		m.parts = m.tabs.OverTime(width)
	}
	m.without = nil
	if len(m.tabs.Open().Places) == 0 {
		m.without = m.tabs.CountWithout()
	}
	m.brush.to = max(0, min(m.brush.to, len(m.parts)-1))
	m.brush.from = max(0, min(m.brush.from, len(m.parts)-1))
	if m.focus == onFilters {
		m.suggestAgain()
	}
}

// changed is for after the filters, the sorting or the tab changed.
func (m *Model) changed() {
	m.place().offset, m.place().first, m.field = 0, 0, 0
	m.look()
}

func (m *Model) place() *place {
	tab := m.tabs.Open()
	if m.places[tab] == nil {
		m.places[tab] = &place{}
	}
	return m.places[tab]
}

func (m *Model) scroll() {
	tab, at, page := m.tabs.Open(), m.place(), m.page()
	at.offset = min(at.offset, tab.Selected)
	at.offset = max(at.offset, tab.Selected-page+1)
	at.offset = max(0, min(at.offset, len(tab.Places)-page))
}

// page is how many rows fit.
func (m *Model) page() int { return m.layout().Rows }

func (m *Model) selected() (query.Line, schema.Explained, bool) {
	at, ok := m.tabs.SelectedPlace()
	if !ok {
		return query.Line{}, schema.Explained{}, false
	}
	return m.tabs.Line(at), m.tabs.Explain(at), true
}

func (m *Model) fieldNamed(name string) schema.Field {
	for _, f := range m.tabs.Summary().Fields {
		if f.Name == name {
			return f
		}
	}
	return schema.Field{Name: name}
}

func toneOf(severity schema.Severity) components.Tone {
	switch severity {
	case schema.Error, schema.Fatal:
		return components.Danger
	case schema.Warn:
		return components.Warning
	case schema.Info:
		return components.Info
	default:
		return components.Faint
	}
}
