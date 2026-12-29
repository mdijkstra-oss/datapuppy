package schema

import (
	"fmt"
	"time"
)

// Explained is what a line says. What it does not have is empty.
type Explained struct {
	Time     time.Time
	Level    string // as it was logged
	Severity Severity
	Message  string
}

// Explain reads a line of a file. Use the latest summary, also for older lines,
// because the first lines may not show yet which field is the message.
func (s Summary) Explain(file string, r Record) Explained {
	names := s.NamesIn(file)
	return Explained{
		Time:     s.TimeOf(file, r),
		Level:    display(r.Value(names.Level)),
		Severity: s.SeverityOf(file, r),
		Message:  display(r.Value(names.Message)),
	}
}

// TimeOf is only the time of what Explain gives, and much quicker.
func (s Summary) TimeOf(file string, r Record) time.Time {
	at, _ := ParseTime(r.Value(s.NamesIn(file).Time))
	return at
}

func (s Summary) SeverityOf(file string, r Record) Severity {
	return ParseSeverity(r.Value(s.NamesIn(file).Level))
}

// NamesIn gives the names that this file uses.
func (s Summary) NamesIn(file string) Names {
	if names, ok := s.Files[file]; ok {
		return names
	}
	return s.Names
}

func display(value any) string {
	if value == nil {
		return ""
	}
	return fmt.Sprint(value)
}
