package report

import (
	"bytes"
	"encoding/json"
)

// object is a JSON object that keeps its names in the order they were added.
type object struct{ text bytes.Buffer }

func (o *object) add(name string, value any) {
	if o.text.Len() > 0 {
		o.text.WriteByte(',')
	}
	o.write(name)
	o.text.WriteByte(':')
	o.write(value)
}

// write can't fail, because the values came from JSON.
func (o *object) write(value any) {
	encoder := json.NewEncoder(&o.text)
	encoder.SetEscapeHTML(false)
	_ = encoder.Encode(value)
	o.text.Truncate(len(bytes.TrimRight(o.text.Bytes(), "\n")))
}

func (o *object) String() string { return "{" + o.text.String() + "}" }
