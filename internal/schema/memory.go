package schema

const (
	longestShared = 64 // bytes
	mostShared    = 50_000
)

// sharedTexts keeps one copy of the short texts that lines have in common.
type sharedTexts map[string]any

func (s sharedTexts) same(value any) any {
	text, ok := value.(string)
	if !ok || len(text) > longestShared {
		return value
	}
	if known, ok := s[text]; ok {
		return known
	}
	if len(s) < mostShared {
		s[text] = value
	}
	return value
}
