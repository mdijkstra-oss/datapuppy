package schema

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
	return f.lastWordIn("level", "lvl", "levelname", "loglevel", "severity", "sev") || f.namedExactly("levelname", "messagetype")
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

func (s *Schema) find(matches func(*field) bool) *field {
	if i := slices.IndexFunc(s.fields, matches); i >= 0 {
		return s.fields[i]
	}
	return nil
}

func (s *Schema) onMostLines(f *field) bool { return f.lines*2 >= s.lines }

// mainField finds a field of this type that is on most lines, with the best name.
func (s *Schema) mainField(t Type, bestNameFirst ...func(*field) bool) *field {
	for _, named := range bestNameFirst {
		f := s.find(func(f *field) bool { return named(f) && f.kind() == t && s.onMostLines(f) })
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

func (s *Schema) names() Names {
	return Names{Time: nameOf(s.timeField()), Level: nameOf(s.levelField()), Message: nameOf(s.messageField())}
}

func (s *Schema) timeField() *field {
	return s.mainField(Time, exactly("timestamp", "time", "ts", "asctime", "datetime"), (*field).namedLikeTime, anyName)
}

func (s *Schema) levelField() *field {
	return s.mainField(Level, exactly("level", "severity", "levelname", "lvl"), anyName)
}

func (s *Schema) messageField() *field {
	nested := func(f *field) bool { return f.lastWordIn("message", "msg") && !f.isErrorText() }
	return s.mainField(Text, exactly("message"), exactly("msg"), exactly("event"), nested, exactly("description"), exactly("text"))
}

func (s *Schema) columns() []string {
	message, errorText := s.messageField(), s.find((*field).isErrorText)
	var names []string
	for _, f := range []*field{message, errorText} {
		if f != nil {
			names = append(names, f.name)
		}
	}
	for _, f := range slices.SortedStableFunc(slices.Values(s.fields), s.bestColumnFirst) {
		if f != message && f != errorText && s.worthAColumn(f) {
			names = append(names, f.name)
		}
	}
	return names
}

// bestColumnFirst puts common fields before rare ones, the common ones by how
// deep they are nested and the rare ones by how many lines have them.
func (s *Schema) bestColumnFirst(a, b *field) int {
	aCommon, bCommon := s.onMostLines(a), s.onMostLines(b)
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

func (s *Schema) worthAColumn(f *field) bool {
	repeatsLevel := f.namedLikeLevel() && s.levelField() != nil
	alwaysTheSame := s.lines > 1 && f.lines == s.lines && len(f.texts.counts) == 1
	isUnfit := slices.Contains([]Type{Time, Level, List}, f.kind())
	return !isUnfit && f.depth() <= maxColumnDepth && !repeatsLevel && !alwaysTheSame && !f.namedLikeID()
}

// depth is 1 for a top-level field.
func (f *field) depth() int { return strings.Count(f.name, ".") + 1 }
