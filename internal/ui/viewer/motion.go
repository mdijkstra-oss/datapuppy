package viewer

import (
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/mdijkstra-oss/datapuppy/internal/ui/tokens"
)

const framesPerSecond = 30

// motion is what is on the screen only for a moment.
type motion struct {
	running   bool      // the next frame is on its way
	lastOld   time.Time // when lines came in that were already there
	pill      int
	pillAt    time.Time
	message   string
	messageAt time.Time
}

// fading goes from 1 to 0.
func fading(since time.Time, now time.Time, duration time.Duration) float64 {
	if since.IsZero() || now.Before(since) {
		return 0
	}
	return max(0, 1-float64(now.Sub(since))/float64(duration))
}

// reading is true while the lines that were already there still come in.
func (m *motion) reading(now time.Time) bool {
	const pause = 300 * time.Millisecond
	return fading(m.lastOld, now, pause) > 0
}

func (m *motion) busy(now time.Time) bool {
	return m.reading(now) || fading(m.pillAt, now, tokens.Flash) > 0 || fading(m.messageAt, now, tokens.Message) > 0
}

func (m *Model) nextFrame() tea.Cmd {
	if m.motion.running || !m.stale && !m.counting.waits(m.now) && !m.wheel.moves && !m.motion.busy(m.now) {
		return nil
	}
	m.motion.running = true
	return tea.Tick(time.Second/framesPerSecond, func(time.Time) tea.Msg { return FrameMsg{} })
}

func (m *Model) say(message string) { m.motion.message, m.motion.messageAt = message, m.now }

func (m *Model) flash(pill int) { m.motion.pill, m.motion.pillAt = pill, m.now }
