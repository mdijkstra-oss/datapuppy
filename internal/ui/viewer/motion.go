package viewer

import (
	"math"
	"slices"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/harmonica"

	"github.com/mdijkstra-oss/datapuppy/internal/tabs"
	"github.com/mdijkstra-oss/datapuppy/internal/ui/tokens"
)

const framesPerSecond = 30

// motion is everything that moves for a moment.
type motion struct {
	running bool
	spring  harmonica.Spring
	height  float64 // of the dropdown
	speed   float64
	target  float64

	new       []arrived
	lastOld   time.Time
	lit       map[*tabs.Tab]time.Time
	pill      int
	pillAt    time.Time
	message   string
	messageAt time.Time
}

type arrived struct {
	from int // the place of the first line
	at   time.Time
}

func newMotion() motion {
	return motion{
		spring: harmonica.NewSpring(harmonica.FPS(framesPerSecond), tokens.GrowSpeed, tokens.GrowDamping),
		lit:    map[*tabs.Tab]time.Time{},
	}
}

func (m *motion) arrived(from int, old bool, now time.Time) {
	if old {
		m.lastOld = now
		return
	}
	m.new = slices.DeleteFunc(m.new, func(a arrived) bool { return now.Sub(a.at) > tokens.Glow })
	m.new = append(m.new, arrived{from, now})
}

func (m *motion) aim(height int) {
	m.target = float64(height)
	if height == 0 {
		m.height, m.speed = 0, 0
	}
}

func (m *motion) frame() {
	m.running = false
	m.height, m.speed = m.spring.Update(m.height, m.speed, m.target)
	if math.Abs(m.height-m.target) < .1 && math.Abs(m.speed) < .1 {
		m.height, m.speed = m.target, 0
	}
}

// fading goes from 1 to 0.
func fading(since time.Time, now time.Time, duration time.Duration) float64 {
	if since.IsZero() || now.Before(since) {
		return 0
	}
	return max(0, 1-float64(now.Sub(since))/float64(duration))
}

func (m *motion) glow(place int, now time.Time) float64 {
	for _, a := range slices.Backward(m.new) {
		if place >= a.from {
			return fading(a.at, now, tokens.Glow)
		}
	}
	return 0
}

func (m *motion) beat(now time.Time) float64 {
	if len(m.new) == 0 {
		return 0
	}
	return fading(m.new[len(m.new)-1].at, now, tokens.Glow)
}

// reading is true while the lines that were already there still come in.
func (m *motion) reading(now time.Time) bool {
	const pause = 300 * time.Millisecond
	return fading(m.lastOld, now, pause) > 0
}

func (m *motion) busy(now time.Time) bool {
	busy := m.height != m.target || m.beat(now) > 0 || m.reading(now) ||
		fading(m.pillAt, now, tokens.Flash) > 0 || fading(m.messageAt, now, tokens.Message) > 0
	for _, at := range m.lit {
		busy = busy || fading(at, now, tokens.Light) > 0
	}
	return busy
}

func (m *Model) nextFrame() tea.Cmd {
	if m.motion.running || !m.stale && !m.motion.busy(m.now) {
		return nil
	}
	m.motion.running = true
	return tea.Tick(time.Second/framesPerSecond, func(time.Time) tea.Msg { return FrameMsg{} })
}

func (m *Model) say(message string) { m.motion.message, m.motion.messageAt = message, m.now }

func (m *Model) flash(pill int) { m.motion.pill, m.motion.pillAt = pill, m.now }

// openLines is how far the dropdown has grown.
func (m *motion) openLines() int { return int(math.Round(m.height)) }
