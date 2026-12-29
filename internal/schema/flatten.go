package schema

import (
	"encoding/json"
	"math"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unsafe"
)

// Parser reads lines of a log. Several can work on the same log at once.
type Parser struct {
	forms    *forms
	start    *step
	steps    int
	prefixes map[key]string

	// The line that is being read.
	text   string
	at     *step
	names  []string
	starts []int
	places map[string]int  // of the names, only filled when a step is new
	passed json.RawMessage // only to go on after a value
}

// key is a name in an object. in is the full name of that object with a dot, or empty.
type key struct{ in, name string }

// step is a point in a line, after some fields. Most lines have the same fields as an
// earlier one, and then follow the same steps. A step only knows what can come next: a
// list of all names before it would take far too much memory for a line with many.
type step struct {
	form *form // nil until a line ended here
	last next
	next map[key]next // nil until there is more than one
}

type next struct {
	key  key
	name string
	slot int // the place of the value, which is an earlier one if a name is repeated
	step *step
}

// Parse gives a record for each line that is a JSON object, and ignores the others.
func (p *Parser) Parse(lines []string) []Record {
	records := make([]Record, 0, len(lines))
	var all []uint16
	for _, line := range lines {
		if p.parse(line) {
			records = append(records, Record{text: p.text, form: p.form()})
			for _, start := range p.starts {
				if startsIn(p.text) == 2 {
					all = append(all, uint16(start>>16))
				}
				all = append(all, uint16(start))
			}
		}
	}
	p.text = "" // or it keeps these lines in memory
	all = slices.Clone(all)
	for i := range records {
		count := len(records[i].form.names) * startsIn(records[i].text)
		records[i].starts, all = all[:count:count], all[count:]
	}
	return records
}

func (p *Parser) parse(line string) bool {
	line = strings.Trim(line, " \t\r\n")
	if line == "" || line[0] != '{' || uint64(len(line)) > math.MaxUint32 || !isValid(line) {
		return false
	}
	const mostSteps = 50_000 // for a log that has other names on every line
	if p.start == nil || p.steps > mostSteps {
		p.start, p.steps, p.prefixes = &step{}, 0, map[key]string{}
	}
	p.text, p.at, p.names, p.starts, p.places = line, p.start, p.names[:0], p.starts[:0], nil
	decoder := json.NewDecoder(strings.NewReader(line))
	_, _ = decoder.Token()
	p.object(decoder, "")
	return true
}

func isValid(line string) bool { return json.Valid(unsafe.Slice(unsafe.StringData(line), len(line))) }

func (p *Parser) form() *form {
	if p.at.form == nil {
		p.at.form = p.forms.with(slices.Clone(p.names))
	}
	return p.at.form
}

// object reads the fields until the end of an object. A null counts as not being
// there. The line is known to be valid, so there are no errors to look at.
func (p *Parser) object(decoder *json.Decoder, in string) {
	for decoder.More() {
		token, _ := decoder.Token()
		name, _ := token.(string)
		start := startAfter(p.text, int(decoder.InputOffset()))
		if p.text[start] == '{' {
			_, _ = decoder.Token()
			p.object(decoder, p.inside(key{in, name}))
			continue
		}
		_ = decoder.Decode(&p.passed)
		if p.text[start] != 'n' {
			p.add(key{in, name}, start)
		}
	}
	_, _ = decoder.Token()
}

// startAfter gives the place of the value that follows a name.
func startAfter(line string, name int) int {
	return len(line) - len(strings.TrimLeft(line[name:], ": \t\r\n"))
}

func (p *Parser) inside(k key) string {
	in, ok := p.prefixes[k]
	if !ok {
		in = k.in + k.name + "."
		p.prefixes[k] = in
	}
	return in
}

func (p *Parser) add(k key, start int) {
	to := p.at.last
	if to.key != k || to.step == nil {
		var ok bool
		if to, ok = p.at.next[k]; !ok {
			to = p.newStep(k)
		}
		p.at.last = to
	}
	if to.slot == len(p.starts) {
		p.names, p.starts = append(p.names, to.name), append(p.starts, start)
	} else {
		p.starts[to.slot] = start
	}
	p.at = to.step
}

func (p *Parser) newStep(k key) next {
	p.steps++
	name := p.forms.name(k.in + k.name)
	to := next{k, name, p.placeOf(name), &step{}}
	if at := p.at; at.last.step != nil {
		if at.next == nil {
			at.next = map[key]next{at.last.key: at.last}
		}
		at.next[k] = to
	}
	return to
}

// placeOf gives where a name is in this line, or the next place if it is new.
func (p *Parser) placeOf(name string) int {
	if p.places == nil {
		p.places = map[string]int{}
	}
	for i := len(p.places); i < len(p.names); i++ {
		p.places[p.names[i]] = i
	}
	if place, ok := p.places[name]; ok {
		return place
	}
	return len(p.names)
}

// forms has each form and each name of a log once.
type forms struct {
	lock  sync.Mutex
	known map[string]*form
	names map[string]string
}

func newForms() *forms { return &forms{known: map[string]*form{}, names: map[string]string{}} }

func (s *forms) with(names []string) *form {
	s.lock.Lock()
	defer s.lock.Unlock()
	id := idOf(names)
	if s.known[id] == nil {
		s.known[id] = &form{names}
	}
	return s.known[id]
}

// idOf has the length of each name, because a name can contain anything.
func idOf(names []string) string {
	var id strings.Builder
	for _, name := range names {
		id.WriteString(strconv.Itoa(len(name)) + ":" + name)
	}
	return id.String()
}

func (s *forms) name(name string) string {
	s.lock.Lock()
	defer s.lock.Unlock()
	if known, ok := s.names[name]; ok {
		return known
	}
	s.names[name] = name
	return name
}
