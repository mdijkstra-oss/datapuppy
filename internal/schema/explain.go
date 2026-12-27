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
	at, _ := ParseTime(r.Fields[names.Time])
	level := r.Fields[names.Level]
	return Explained{
		Time:     at,
		Level:    display(level),
		Severity: ParseSeverity(level),
		Message:  display(r.Fields[names.Message]),
	}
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
