package viewer

import tea "charm.land/bubbletea/v2"

// wheel collects how far the mouse wheel or trackpad moved since the last frame. A
// flick gives moves faster than the screen can be drawn. Drawing each of them would
// go on long after the fingers stopped.
type wheel struct {
	lines int
	moves bool // it moved in this frame
}

// wheelLater leaves a move for the next frame, if there will be one.
func (m *Model) wheelLater(msg tea.Msg) bool {
	turned, ok := msg.(tea.MouseWheelMsg)
	if !ok || !m.motion.running {
		return false
	}
	m.wheel.lines += linesOf(turned.Button)
	return true
}

// catchUp makes the moves that were left for later.
func (m *Model) catchUp() {
	lines := m.wheel.lines
	m.wheel = wheel{moves: lines != 0}
	if lines != 0 {
		m.roll(lines)
	}
}

func (m *Model) turn(button tea.MouseButton) {
	m.wheel.moves = true
	m.roll(linesOf(button))
}

// roll moves through what is in front.
func (m *Model) roll(lines int) {
	switch {
	case m.focus == onHelp:
	case m.focus == onColumns:
		m.picker.selected = max(0, min(len(m.picker.names())-1, m.picker.selected+lines))
	case m.hasDropdown():
		m.typing.option = max(0, min(len(m.typing.suggestions)-1, m.typing.option+lines))
		m.fillDropdown()
	default:
		m.move(lines)
	}
}

func linesOf(button tea.MouseButton) int {
	const lines = 3
	switch button {
	case tea.MouseWheelUp:
		return -lines
	case tea.MouseWheelDown:
		return lines
	default:
		return 0
	}
}
