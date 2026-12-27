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
	names, ok := s.Files[file]
	if !ok {
		names = s.Names
	}
	at, _ := ParseTime(r.Fields[names.Time])
	level := r.Fields[names.Level]
	return Explained{
		Time:     at,
		Level:    display(level),
		Severity: ParseSeverity(level),
		Message:  display(r.Fields[names.Message]),
	}
}

func display(value any) string {
	if value == nil {
		return ""
	}
	return fmt.Sprint(value)
}
