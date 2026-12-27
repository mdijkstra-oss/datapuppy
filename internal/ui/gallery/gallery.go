// Package gallery has every part and screen of the UI in each of its states, with
// fixed data, to look at without running the app.
package gallery

import (
	"slices"
	"strings"

	"structured-logs-tui/internal/ui/components"
)

// All gives the parts, whose previews are in their own files, and then the screens.
func All() []components.Preview {
	return slices.Concat(components.Previews(), screens())
}

// Matching gives the previews whose name starts with this.
func Matching(name string) []components.Preview {
	return slices.DeleteFunc(All(), func(p components.Preview) bool { return !strings.HasPrefix(p.Name, name) })
}
