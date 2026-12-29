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
	return apart(left.String(), right, h.Width)
}

// Keys shows which keys work now, as many as fit, and a short message.
type Keys struct {
	Width   int
	Keys    []Key
	Message string
}

type Key struct{ Key, Does string }

func (k Keys) View() string {
	message := colored(k.Message, tokens.Notice)
	left := ""
	for _, key := range k.Keys {
		next := left + colored(key.Key, tokens.Text) + " " + colored(key.Does, tokens.Faint) + "   "
		if ansi.StringWidth(next)+ansi.StringWidth(message) > k.Width {
			break
		}
		left = next
	}
	return apart(left, message, k.Width)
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
