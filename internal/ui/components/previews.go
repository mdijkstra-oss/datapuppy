package components

import "slices"

// Preview is a part in one of its states, to look at without running the app. The
// previews of a part are at the bottom of its file.
type Preview struct {
	Name  string // such as "pill/selected"
	Shows string
	Draw  func() string
}

// Previews gives the previews of all parts, in the order to look at them.
func Previews() []Preview {
	return slices.Concat(
		pillPreviews(), filterBarPreviews(), dropdownPreviews(),
		tablePreviews(), detailsPreviews(),
		headerPreviews(), tabBarPreviews(), chartPreviews(), pickerPreviews(), keysPreviews(), noticePreviews(), dogPreviews(),
	)
}

// How wide a part is in its previews.
const (
	wide   = 110
	narrow = 60
)
