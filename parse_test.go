package main

import (
	"math"
	"strconv"
	"testing"
	"time"
)

func TestParseUnixUnits(t *testing.T) {
	cases := []struct {
		name     string
		input    string
		wantUnit string
		wantUnix int64
	}{
		{"seconds", "1734580000", "s", 1734580000},
		{"milliseconds", "1734580000123", "ms", 1734580000},
		{"microseconds", "1734580000123456", "us", 1734580000},
		{"nanoseconds", "1734580000123456789", "ns", 1734580000},
		{"negative seconds", "-86400", "s", -86400},
		{"zero", "0", "s", 0},
		{"min int64", strconv.FormatInt(math.MinInt64, 10), "ns", time.Unix(0, math.MinInt64).Unix()},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, unit, err := Parse(tc.input, time.UTC)
			if err != nil {
				t.Fatalf("Parse(%q) unexpected error: %v", tc.input, err)
			}
			if unit != tc.wantUnit {
				t.Errorf("unit = %q, want %q", unit, tc.wantUnit)
			}
			if got.Unix() != tc.wantUnix {
				t.Errorf("Unix() = %d, want %d", got.Unix(), tc.wantUnix)
			}
		})
	}
}

func TestParseDatetime(t *testing.T) {
	jst := time.FixedZone("JST", 9*3600)

	cases := []struct {
		name     string
		input    string
		wantUnix int64
	}{
		{"RFC3339 UTC", "2024-12-19T03:46:40Z", 1734580000},
		{"RFC3339 with offset", "2024-12-19T12:46:40+09:00", 1734580000},
		{"naive datetime uses loc", "2024-12-19 12:46:40", 1734580000},
		{"date only uses loc midnight", "2024-12-19", 1734534000},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, unit, err := Parse(tc.input, jst)
			if err != nil {
				t.Fatalf("Parse(%q) unexpected error: %v", tc.input, err)
			}
			if unit != "" {
				t.Errorf("unit = %q, want empty", unit)
			}
			if got.Unix() != tc.wantUnix {
				t.Errorf("Unix() = %d, want %d", got.Unix(), tc.wantUnix)
			}
		})
	}
}

func TestParseFractionalUnix(t *testing.T) {
	cases := []struct {
		name     string
		input    string
		wantSec  int64
		wantNsec int
	}{
		{"milliseconds", "1734580000.123", 1734580000, 123000000},
		{"nanoseconds", "1734580000.123456789", 1734580000, 123456789},
		{"sub-nanosecond truncated", "1734580000.1234567899", 1734580000, 123456789},
		{"negative zero", "-0.5", -1, 500000000},
		{"negative seconds", "-1.25", -2, 750000000},
		{"explicit plus", "+1734580000.5", 1734580000, 500000000},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, unit, err := Parse(tc.input, time.UTC)
			if err != nil {
				t.Fatalf("Parse(%q) unexpected error: %v", tc.input, err)
			}
			if unit != "s" {
				t.Errorf("unit = %q, want %q", unit, "s")
			}
			if got.Unix() != tc.wantSec || got.Nanosecond() != tc.wantNsec {
				t.Errorf("got (%d, %d), want (%d, %d)", got.Unix(), got.Nanosecond(), tc.wantSec, tc.wantNsec)
			}
		})
	}
}

func TestParseErrors(t *testing.T) {
	for _, input := range []string{"", "   ", "not-a-timestamp", "1734580000.", ".5", "1.2.3", "1.abc"} {
		if _, _, err := Parse(input, time.UTC); err == nil {
			t.Errorf("Parse(%q) expected error, got nil", input)
		}
	}
}
