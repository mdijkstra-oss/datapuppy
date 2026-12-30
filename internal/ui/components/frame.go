package components

import (
	"slices"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/mdijkstra-oss/datapuppy/internal/ui/tokens"
)

// State is how the log is doing.
type State int

const (
	Live State = iota
	Loading
	Paused
	Ended
	Failed
)

// Header has the name of the log and how it is doing.
type Header struct {
	Width int
	App   string
	Log   string
	State State
	Note  string
}

func (h Header) View() string {
	var left strings.Builder
	name := []rune(h.App)
	for i, c := range tokens.BrandGradient(len(name))[:len(name)] {
		left.WriteString(paint(string(name[i]), look{text: c, bold: true}))
	}
	log, isCut := strings.CutSuffix(h.Log, tokens.Ellipsis)
	left.WriteString(colored("  "+log, tokens.Text))
	if isCut {
		left.WriteString(colored(tokens.Ellipsis, tokens.Faint))
	}

	return apart(left.String(), h.state(), h.Width)
}

// IsState is true for the place of how the log is doing.
func (h Header) IsState(x int) bool { return x < h.Width && x >= h.Width-ansi.StringWidth(h.state()) }

func (h Header) state() string {
	var right string
	switch h.State {
	case Live:
		right = colored(tokens.Dot, tokens.Success) + colored(" live", tokens.Muted)
	case Loading:
		right = colored(tokens.EmptyDot+" reading", tokens.AccentSoft)
	case Paused:
		right = colored(tokens.Paused+" paused", tokens.Warning)
	case Ended:
		right = colored(tokens.EmptyDot+" ended", tokens.Muted)
	case Failed:
		right = colored(tokens.Alert+" stopped", tokens.Danger)
	}
	if h.Note != "" {
		right += colored(" · "+h.Note, tokens.Muted)
	}
	return right
}

// Keys shows which keys work now, as many as fit, and a short message.
type Keys struct {
	Width   int
	Keys    []Key
	Message string
}

type Key struct{ Key, Does string }

func (k Keys) View() string {
	left := ""
	for _, key := range k.fitting() {
		left += key.view()
	}
	return apart(left, colored(k.Message, tokens.Notice), k.Width)
}

func (k Key) view() string {
	return colored(k.Key, tokens.Text) + " " + colored(k.Does, tokens.Faint) + strings.Repeat(" ", keyGap)
}

const keyGap = 3

func (k Keys) fitting() []Key {
	width := ansi.StringWidth(k.Message)
	for i, key := range k.Keys {
		if width += ansi.StringWidth(key.view()); width > k.Width {
			return k.Keys[:i]
		}
	}
	return k.Keys
}

// At gives the key at this place, or nothing. Of several, such as ↑↓, it is the one
// that is pointed at.
func (k Keys) At(x int) string {
	for _, key := range k.fitting() {
		width := ansi.StringWidth(key.view())
		if x >= width {
			x -= width
			continue
		}
		several := []rune(strings.ReplaceAll(key.Key, " ", ""))
		isOne := len(several) == 1 || several[0] >= 'a' && several[0] <= 'z'
		switch {
		case x < 0 || x >= width-keyGap:
			return ""
		case isOne:
			return key.Key
		case x < ansi.StringWidth(key.Key):
			return strings.TrimSpace(string([]rune(key.Key)[x]))
		}
		return ""
	}
	return ""
}

// Help lists all keys. A key without a name leaves a gap.
type Help struct {
	Width int
	Keys  []Key
}

func (h Help) View() string {
	const keyWidth = 23
	lines := []string{""}
	for _, key := range h.Keys {
		lines = append(lines, paint(fit("  "+key.Key, keyWidth), look{text: tokens.AccentSoft, ground: tokens.Panel})+
			paint(key.Does, look{text: tokens.Text, ground: tokens.Panel}))
	}
	return panel{width: h.Width, title: "keys", focused: true, ground: tokens.Panel}.view(append(lines, ""))
}

func headerPreviews() []Preview {
	header := func(name, shows string, state State, note string) Preview {
		h := Header{Width: wide, App: "◆ datapuppy", Log: "api-server.jsonl", State: state, Note: note}
		return Preview{"header/" + name, shows, h.View}
	}
	return []Preview{
		header("live", "Following the log", Live, ""),
		{"header/pipe", "Dots after the name of a command that is not shown in full", Header{Width: wide, App: "◆ datapuppy", Log: "log stream …"}.View},
		header("reading", "Still reading what was already there", Loading, "48,000 lines"),
		header("paused", "New lines wait", Paused, "5 waiting"),
		header("ended", "A pipe that has ended", Ended, ""),
		header("stopped", "Reading failed", Failed, "permission denied"),
	}
}

var SampleKeys = []Key{{Key: "/", Does: "filter"}, {Key: "s", Does: "sort"}, {Key: "enter", Does: "open"}, {Key: "?", Does: "all keys"}}

func keysPreviews() []Preview {
	return []Preview{
		{"keys/normal", "Which keys work now", Keys{Width: wide, Keys: SampleKeys}.View},
		{"keys/message", "A short message on the right", Keys{Width: narrow, Keys: SampleKeys, Message: "Copied the line"}.View},
		{"help/normal", "All keys", Help{Width: 62, Keys: append(slices.Clone(SampleKeys), Key{}, Key{Key: "q", Does: "quit"})}.View},
	}
}
