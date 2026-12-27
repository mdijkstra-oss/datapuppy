package logs

import (
	"cmp"
	"regexp"
	"slices"
	"strings"
)

const maxColumnDepth = 2

var wordPattern = regexp.MustCompile(`[A-Z]+[a-z]*|[a-z]+|[0-9]+`)

// wordsOf splits "http.requestId" into http, request and id.
func wordsOf(name string) []string {
	return strings.Fields(strings.ToLower(strings.Join(wordPattern.FindAllString(name, -1), " ")))
}

func (f *field) lastWordIn(words ...string) bool {
	return len(f.words) > 0 && slices.Contains(words, f.words[len(f.words)-1])
}

func (f *field) namedExactly(names ...string) bool {
	return slices.Contains(names, strings.Join(f.words, ""))
}

func (f *field) namedLikeLevel() bool {
	return f.lastWordIn("level", "lvl", "levelname", "loglevel", "severity", "sev") || f.namedExactly("levelname")
}

func (f *field) namedLikeTime() bool {
	return f.lastWordIn("time", "timestamp", "ts", "datetime", "date", "asctime", "at")
}

func (f *field) namedLikeID() bool { return f.lastWordIn("id", "uuid", "guid") }

func (f *field) isErrorText() bool {
	words := f.words
	if len(words) > 1 && f.lastWordIn("message", "msg", "text") {
		words = words[:len(words)-1]
	}
	return len(words) > 0 && slices.Contains([]string{"error", "err", "exception"}, words[len(words)-1]) && f.kind() == Text
}

func nameOf(f *field) string {
	if f == nil {
		return ""
	}
	return f.name
}

func (l *Log) find(matches func(*field) bool) *field {
	if i := slices.IndexFunc(l.fields, matches); i >= 0 {
		return l.fields[i]
	}
	return nil
}

func (l *Log) onMostLines(f *field) bool { return f.lines*2 >= l.lines }

// mainField finds a field of this type that is on most lines, with the best name.
func (l *Log) mainField(t Type, bestNameFirst ...func(*field) bool) *field {
	for _, named := range bestNameFirst {
		f := l.find(func(f *field) bool { return named(f) && f.kind() == t && l.onMostLines(f) })
		if f != nil {
			return f
		}
	}
	return nil
}

func exactly(names ...string) func(*field) bool {
	return func(f *field) bool { return f.namedExactly(names...) }
}

func anyName(*field) bool { return true }

func (l *Log) timeField() *field {
	return l.mainField(Time, exactly("timestamp", "time", "ts", "asctime", "datetime"), (*field).namedLikeTime, anyName)
}

func (l *Log) levelField() *field {
	return l.mainField(Level, exactly("level", "severity", "levelname", "lvl"), anyName)
}

func (l *Log) messageField() *field {
	nested := func(f *field) bool { return f.lastWordIn("message", "msg") && !f.isErrorText() }
	return l.mainField(Text, exactly("message"), exactly("msg"), exactly("event"), nested, exactly("description"), exactly("text"))
}

func (l *Log) columns() []string {
	message, errorText := l.messageField(), l.find((*field).isErrorText)
	var names []string
	for _, f := range []*field{message, errorText} {
		if f != nil {
			names = append(names, f.name)
		}
	}
	for _, f := range slices.SortedStableFunc(slices.Values(l.fields), l.bestColumnFirst) {
		if f != message && f != errorText && l.worthAColumn(f) {
			names = append(names, f.name)
		}
	}
	return names
}

// bestColumnFirst puts common fields before rare ones, the common ones by how
// deep they are nested and the rare ones by how many lines have them.
func (l *Log) bestColumnFirst(a, b *field) int {
	aCommon, bCommon := l.onMostLines(a), l.onMostLines(b)
	switch {
	case aCommon && bCommon:
		return cmp.Compare(a.depth(), b.depth())
	case !aCommon && !bCommon:
		return cmp.Or(cmp.Compare(b.lines, a.lines), cmp.Compare(a.depth(), b.depth()))
	case aCommon:
		return -1
	}
	return 1
}

func (l *Log) worthAColumn(f *field) bool {
	switch f.kind() {
	case Time, Level, List:
		return false
	}
	repeatsLevel := f.namedLikeLevel() && l.levelField() != nil
	alwaysTheSame := l.lines > 1 && f.lines == l.lines && len(f.texts.counts) == 1
	return f.depth() <= maxColumnDepth && !repeatsLevel && !alwaysTheSame && !f.namedLikeID()
}

// depth is 1 for a top-level field.
func (f *field) depth() int { return strings.Count(f.name, ".") + 1 }
