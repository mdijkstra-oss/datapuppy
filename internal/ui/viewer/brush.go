package viewer

import (
	"strings"
	"time"
)

// brush is the time range that is being selected on the chart.
type brush struct {
	from, to int
	anchored bool
	dragging bool // with the mouse
	held     held
}

// held is an arrow that is held down. Most terminals don't say that it is, but then the
// same key comes in very quickly.
type held struct {
	key         string
	since, last time.Time
}

// steps is how far this press goes: one step at first, and more the longer it is held.
func (h *held) steps(key string, now time.Time) int {
	const (
		quickly = 150 * time.Millisecond // faster than someone can press it again and again
		slow    = 500 * time.Millisecond // one step at a time, to be precise
		faster  = 250 * time.Millisecond // until it goes one step further
		most    = 6
	)
	if key != h.key || now.Sub(h.last) > quickly {
		h.key, h.since = key, now
	}
	h.last = now
	if now.Sub(h.since) < slow {
		return 1
	}
	return min(most, 2+int((now.Sub(h.since)-slow)/faster))
}

func (m *Model) startBrush() {
	if len(m.parts) == 0 || m.layout().ChartHeight == 0 {
		return
	}
	last := len(m.parts) - 1
	m.goTo(onChart)
	m.brush = brush{from: last, to: last}
}

func (m *Model) chartKey(name string) {
	const far = 10
	near := m.brush.held.steps(name, m.now)
	steps := map[string]int{
		"left": -near, "right": near, "shift+left": -near, "shift+right": near,
		"ctrl+left": -far, "alt+left": -far, "pgup": -far, "ctrl+right": far, "alt+right": far, "pgdown": far,
		"home": -len(m.parts), "end": len(m.parts),
	}
	switch name {
	case "space":
		m.brush.anchored = !m.brush.anchored
		m.brush.from = m.brush.to
	case "enter":
		m.zoom()
	case "esc", "h":
		m.back()
		m.look()
	default:
		m.brush.anchored = m.brush.anchored || strings.HasPrefix(name, "shift+")
		m.brush.to = max(0, min(len(m.parts)-1, m.brush.to+steps[name]))
		if !m.brush.anchored {
			m.brush.from = m.brush.to
		}
	}
}

// zoom filters on the selected period.
func (m *Model) zoom() {
	m.focus = onTable
	if len(m.parts) > 0 {
		first, last := m.brush.ends()
		m.flash(m.tabs.Zoom(m.parts[first].From, m.parts[last].To))
	}
	m.changed()
}

func (b brush) ends() (first, last int) { return min(b.from, b.to), max(b.from, b.to) }
