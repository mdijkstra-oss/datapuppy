package schema

import (
	"encoding/json"
	"math"
	"strings"
	"time"
)

var severities = map[string]Severity{
	"trace": Trace, "verbose": Trace, "silly": Trace,
	"debug": Debug, "http": Debug,
	"info": Info, "information": Info, "notice": Info,
	"warn": Warn, "warning": Warn,
	"error": Error, "err": Error, "severe": Error,
	"fatal": Fatal, "critical": Fatal, "crit": Fatal, "alert": Fatal, "emergency": Fatal, "panic": Fatal, "dpanic": Fatal,

	// macOS, where a fault is worse than an error. Google Cloud also has a default.
	"default": Info, "fault": Fatal,

	// pino and bunyan
	"10": Trace, "20": Debug, "30": Info, "40": Warn, "50": Error, "60": Fatal,
}

// ParseSeverity reads the value of a level field.
func ParseSeverity(value any) Severity {
	text, _ := textOf(value)
	return severityOf(text)
}

func severityOf(text string) Severity {
	const longest = 11
	if len(text) > longest {
		return Unknown
	}
	return severities[strings.ToLower(text)]
}

// By what is between the date and the time. time.Parse also accepts fractions
// of a second here, after a dot or a comma.
var timeLayouts = map[byte][]string{
	'T': {time.RFC3339, "2006-01-02T15:04:05Z0700", "2006-01-02T15:04:05"},
	' ': {"2006-01-02 15:04:05", "2006-01-02 15:04:05Z07:00", "2006-01-02 15:04:05Z0700"},
}

// ParseTime reads the value of a time field. A time without a zone is UTC.
func ParseTime(value any) (time.Time, bool) {
	switch value := value.(type) {
	case string:
		return parseTimeText(value)
	case json.Number:
		return parseEpoch(value)
	}
	return time.Time{}, false
}

func parseTimeText(text string) (time.Time, bool) {
	if len(text) < len("2006-01-02 15:04:05") || text[4] != '-' {
		return time.Time{}, false
	}
	for _, layout := range timeLayouts[text[10]] {
		if at, err := time.Parse(layout, text); err == nil {
			return at.UTC(), true
		}
	}
	return time.Time{}, false
}

// parseEpoch reads seconds or milliseconds since 1970, for times from 2001 to 2286.
func parseEpoch(value json.Number) (time.Time, bool) {
	number, _ := value.Float64()
	var microseconds float64
	switch {
	case number >= 1e9 && number < 1e10:
		microseconds = number * 1e6
	case number >= 1e12 && number < 1e13:
		microseconds = number * 1e3
	default:
		return time.Time{}, false
	}
	return time.UnixMicro(int64(math.Round(microseconds))).UTC(), true
}

// textOf gives a single value as it was logged, and false for a list or object.
func textOf(value any) (string, bool) {
	switch value := value.(type) {
	case string:
		return value, true
	case json.Number:
		return value.String(), true
	case bool:
		if value {
			return "true", true
		}
		return "false", true
	}
	return "", false
}
