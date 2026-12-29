package schema

import (
	"runtime"
	"sync"
	"sync/atomic"
)

// place is where a value is in the records that are being learned from.
type place struct{ record, slot int32 }

// Learn learns from lines that were parsed for this log. Fields know nothing of each
// other, so they learn at the same time, each from its values in order.
func (s *Schema) Learn(records []Record) {
	s.lines += len(records)
	if s.whole != nil {
		s.whole.lines += len(records)
	}
	s.busy = s.busy[:0]
	for i, r := range records {
		for slot, f := range s.fieldsOf(r.form) {
			if len(f.waiting) == 0 {
				s.busy = append(s.busy, f)
			}
			f.waiting = append(f.waiting, place{int32(i), int32(slot)})
		}
	}
	const few = 100 // records, for which starting others takes longer
	atOnce := 1
	if len(records) > few {
		atOnce = min(len(s.busy), runtime.GOMAXPROCS(0))
	}
	var next atomic.Int64
	var busy sync.WaitGroup
	for range atOnce {
		busy.Go(func() {
			for i := next.Add(1) - 1; i < int64(len(s.busy)); i = next.Add(1) - 1 {
				s.busy[i].learnWaiting(records)
			}
		})
	}
	busy.Wait()
}

func (s *Schema) fieldsOf(form *form) []*field {
	fields, ok := s.byForm[form]
	if ok {
		return fields
	}
	var inWhole []*field
	if s.whole != nil {
		inWhole = s.whole.fieldsOf(form)
	}
	for i, name := range form.names {
		f := s.byName[name]
		if f == nil {
			f = newField(name)
			if inWhole != nil {
				f.whole = inWhole[i]
			}
			s.byName[name] = f
			s.fields = append(s.fields, f)
		}
		fields = append(fields, f)
	}
	s.byForm[form] = fields
	return fields
}

func (f *field) learnWaiting(records []Record) {
	for _, at := range f.waiting {
		value := f.read(records[at.record].at(int(at.slot)))
		f.count(value)
		if f.whole != nil {
			f.whole.count(value)
			f.whole.remember(value)
		} else {
			f.remember(value)
		}
	}
	f.waiting = f.waiting[:0]
}
