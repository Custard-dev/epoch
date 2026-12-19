package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

type Result struct {
	Input     string `json:"input,omitempty"`
	Unit      string `json:"unit,omitempty"`
	Unix      int64  `json:"unix"`
	UnixMilli int64  `json:"unix_ms"`
	UTC       string `json:"utc"`
	Local     string `json:"local"`
}

var tzFormats = []string{
	time.RFC3339Nano,
	time.RFC3339,
	"2006-01-02 15:04:05Z07:00",
	"2006-01-02 15:04:05 -0700",
	"2006-01-02 15:04:05 -07:00",
	"2006-01-02 15:04:05 MST",
}

var localFormats = []string{
	"2006-01-02 15:04:05.999999999",
	"2006-01-02T15:04:05.999999999",
	"2006-01-02 15:04:05",
	"2006-01-02T15:04:05",
	"2006-01-02 15:04",
	"2006-01-02T15:04",
	"2006-01-02",
}

// Parse converts a Unix timestamp (s, ms, us, ns, or fractional s) or a datetime string.
// It returns the parsed time and the detected Unix unit (empty for datetime strings).
func Parse(input string, loc *time.Location) (time.Time, string, error) {
	s := strings.TrimSpace(input)
	if s == "" {
		return time.Time{}, "", fmt.Errorf("empty input")
	}

	if n, err := strconv.ParseInt(s, 10, 64); err == nil {
		t, unit := timeFromUnix(n)
		return t, unit, nil
	}

	if t, ok := parseFractionalUnix(s); ok {
		return t, "s", nil
	}

	for _, layout := range tzFormats {
		if t, err := time.Parse(layout, s); err == nil {
			return t, "", nil
		}
	}

	for _, layout := range localFormats {
		if t, err := time.ParseInLocation(layout, s, loc); err == nil {
			return t, "", nil
		}
	}

	return time.Time{}, "", fmt.Errorf("unrecognized timestamp %q", s)
}

func parseFractionalUnix(s string) (time.Time, bool) {
	secStr, fracStr, ok := strings.Cut(s, ".")
	if !ok || secStr == "" || fracStr == "" {
		return time.Time{}, false
	}

	sec, err := strconv.ParseInt(secStr, 10, 64)
	if err != nil {
		return time.Time{}, false
	}

	var nsec int64
	scale := int64(1e8)
	for i := 0; i < len(fracStr); i++ {
		ch := fracStr[i]
		if ch < '0' || ch > '9' {
			return time.Time{}, false
		}
		if scale > 0 {
			nsec += int64(ch-'0') * scale
			scale /= 10
		}
	}
	if strings.HasPrefix(secStr, "-") {
		nsec = -nsec
	}

	return time.Unix(sec, nsec), true
}

func timeFromUnix(n int64) (time.Time, string) {
	switch {
	case n >= 1e17 || n <= -1e17:
		return time.Unix(0, n), "ns"
	case n >= 1e14 || n <= -1e14:
		return time.UnixMicro(n), "us"
	case n >= 1e11 || n <= -1e11:
		return time.UnixMilli(n), "ms"
	default:
		return time.Unix(n, 0), "s"
	}
}

func newResult(input, unit string, t time.Time, loc *time.Location) Result {
	return Result{
		Input:     input,
		Unit:      unit,
		Unix:      t.Unix(),
		UnixMilli: t.UnixMilli(),
		UTC:       t.UTC().Format(time.RFC3339Nano),
		Local:     t.In(loc).Format(time.RFC3339Nano),
	}
}
