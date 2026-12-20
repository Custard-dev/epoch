package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestRunNow(t *testing.T) {
	var stdout, stderr bytes.Buffer
	now := time.Date(2026, 12, 19, 5, 0, 0, 0, time.UTC)
	jst := time.FixedZone("JST", 9*3600)

	code := run(nil, strings.NewReader(""), &stdout, &stderr, false, now, jst)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr: %s)", code, stderr.String())
	}
	want := "2026-12-19T14:00:00+09:00\t2026-12-19T05:00:00Z\tunix=1797656400\n"
	if stdout.String() != want {
		t.Errorf("stdout = %q, want %q", stdout.String(), want)
	}
}

func TestRunUTCAndMS(t *testing.T) {
	var stdout, stderr bytes.Buffer
	jst := time.FixedZone("JST", 9*3600)

	code := run([]string{"-utc", "-ms", "1734580000123"}, strings.NewReader(""), &stdout, &stderr, false, time.Now(), jst)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr: %s)", code, stderr.String())
	}
	want := "2024-12-19T03:46:40.123Z\tunix_ms=1734580000123\n"
	if stdout.String() != want {
		t.Errorf("stdout = %q, want %q", stdout.String(), want)
	}
}

func TestRunJSONSingle(t *testing.T) {
	var stdout, stderr bytes.Buffer
	jst := time.FixedZone("JST", 9*3600)

	code := run([]string{"-json", "1734580000"}, strings.NewReader(""), &stdout, &stderr, false, time.Now(), jst)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr: %s)", code, stderr.String())
	}

	var got []Result
	if err := json.Unmarshal(stdout.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON %q: %v", stdout.String(), err)
	}
	if len(got) != 1 || got[0].Unix != 1734580000 || got[0].Unit != "s" {
		t.Errorf("unexpected results: %+v", got)
	}
}

func TestRunJSONPipe(t *testing.T) {
	var stdout, stderr bytes.Buffer
	jst := time.FixedZone("JST", 9*3600)

	code := run([]string{"-json"}, strings.NewReader("1734580000\r\n\r\n2024-12-19T03:46:40Z\r\n"), &stdout, &stderr, true, time.Now(), jst)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr: %s)", code, stderr.String())
	}

	var got []Result
	if err := json.Unmarshal(stdout.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON %q: %v", stdout.String(), err)
	}
	if len(got) != 2 {
		t.Fatalf("len(got) = %d, want 2", len(got))
	}
	if got[0].Unix != 1734580000 || got[1].Unix != 1734580000 {
		t.Errorf("unexpected results: %+v", got)
	}
	if got[1].Unit != "" {
		t.Errorf("datetime Unit = %q, want empty", got[1].Unit)
	}
}

func TestRunPartialError(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"1734580000", "bad"}, strings.NewReader(""), &stdout, &stderr, false, time.Now(), time.UTC)
	if code != 1 {
		t.Errorf("exit code = %d, want 1", code)
	}
	if !strings.Contains(stdout.String(), "unix=1734580000") {
		t.Errorf("expected valid entry in stdout, got %q", stdout.String())
	}
	if !strings.Contains(stderr.String(), "unrecognized timestamp") {
		t.Errorf("expected error message in stderr, got %q", stderr.String())
	}
}

func TestRunHelpAndVersion(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"-h"}, strings.NewReader(""), &stdout, &stderr, false, time.Now(), time.UTC); code != 0 {
		t.Errorf("-h exit code = %d, want 0", code)
	}

	stdout.Reset()
	stderr.Reset()
	prev := version
	version = "v0.1.0"
	defer func() { version = prev }()

	if code := run([]string{"-version"}, strings.NewReader(""), &stdout, &stderr, false, time.Now(), time.UTC); code != 0 {
		t.Errorf("-version exit code = %d, want 0", code)
	}
	if strings.TrimSpace(stdout.String()) != "v0.1.0" {
		t.Errorf("version stdout = %q, want %q", stdout.String(), "v0.1.0")
	}
}

func TestRunTZ(t *testing.T) {
	t.Run("valid timezone", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run([]string{"-tz", "America/New_York", "1734580000"}, strings.NewReader(""), &stdout, &stderr, false, time.Now(), time.UTC)
		if code != 0 {
			t.Fatalf("exit code = %d, want 0 (stderr: %s)", code, stderr.String())
		}
		want := "2024-12-18T22:46:40-05:00\t2024-12-19T03:46:40Z\tunix=1734580000\n"
		if stdout.String() != want {
			t.Errorf("stdout = %q, want %q", stdout.String(), want)
		}
	})

	t.Run("utc timezone collapses duplicate column", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run([]string{"-tz", "UTC", "1734580000"}, strings.NewReader(""), &stdout, &stderr, false, time.Now(), time.UTC)
		if code != 0 {
			t.Fatalf("exit code = %d, want 0 (stderr: %s)", code, stderr.String())
		}
		want := "2024-12-19T03:46:40Z\tunix=1734580000\n"
		if stdout.String() != want {
			t.Errorf("stdout = %q, want %q", stdout.String(), want)
		}
	})

	t.Run("invalid timezone", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run([]string{"-tz", "Mars/Olympus", "1734580000"}, strings.NewReader(""), &stdout, &stderr, false, time.Now(), time.UTC)
		if code != 2 {
			t.Fatalf("exit code = %d, want 2", code)
		}
		if !strings.Contains(stderr.String(), "invalid timezone") {
			t.Errorf("stderr = %q, want invalid timezone error", stderr.String())
		}
	})

	t.Run("whitespace-only timezone", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run([]string{"-tz", "   ", "1734580000"}, strings.NewReader(""), &stdout, &stderr, false, time.Now(), time.UTC)
		if code != 2 {
			t.Fatalf("exit code = %d, want 2", code)
		}
		if !strings.Contains(stderr.String(), "invalid timezone") {
			t.Errorf("stderr = %q, want invalid timezone error", stderr.String())
		}
	})

	t.Run("mutually exclusive with utc", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run([]string{"-utc", "-tz", "Asia/Tokyo"}, strings.NewReader(""), &stdout, &stderr, false, time.Now(), time.UTC)
		if code != 2 {
			t.Fatalf("exit code = %d, want 2", code)
		}
		if !strings.Contains(stderr.String(), "cannot be used together") {
			t.Errorf("stderr = %q, want mutual exclusion error", stderr.String())
		}
	})
}

func TestRunDiff(t *testing.T) {
	for _, tc := range []struct {
		name    string
		args    []string
		stdin   string
		piped   bool
		want    string
		wantErr string
		code    int
	}{
		{"text seconds", []string{"-diff", "1734580000", "1734588130"}, "", false, "2h15m30s\tseconds=8130\n", "", 0},
		{"ms and negative duration", []string{"-diff", "-ms", "1734580001500", "1734580000000"}, "", false, "-1.5s\tmilliseconds=-1500\n", "", 0},
		{"piped stdin", []string{"-diff"}, "1734580000\r\n1734580090\r\n", true, "1m30s\tseconds=90\n", "", 0},
		{"wrong arg count", []string{"-diff", "1734580000"}, "", false, "", "exactly 2", 2},
		{"invalid timestamp", []string{"-diff", "1734580000", "bad"}, "", false, "", "unrecognized timestamp", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(tc.args, strings.NewReader(tc.stdin), &stdout, &stderr, tc.piped, time.Now(), time.UTC)
			if code != tc.code {
				t.Fatalf("exit code = %d, want %d (stderr: %s)", code, tc.code, stderr.String())
			}
			if stdout.String() != tc.want {
				t.Errorf("stdout = %q, want %q", stdout.String(), tc.want)
			}
			if tc.wantErr != "" && !strings.Contains(stderr.String(), tc.wantErr) {
				t.Errorf("stderr = %q, want %q", stderr.String(), tc.wantErr)
			}
		})
	}

	t.Run("json with utc", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run([]string{"-diff", "-json", "-utc", "2024-12-19T03:46:40Z", "2024-12-19T04:46:40Z"}, strings.NewReader(""), &stdout, &stderr, false, time.Now(), time.FixedZone("JST", 9*3600))
		if code != 0 {
			t.Fatalf("exit code = %d, want 0 (stderr: %s)", code, stderr.String())
		}
		var got diffResult
		if err := json.Unmarshal(stdout.Bytes(), &got); err != nil {
			t.Fatalf("invalid JSON %q: %v", stdout.String(), err)
		}
		if got.Duration != "1h0m0s" || got.Seconds != 3600 || got.Milliseconds != 3600000 {
			t.Errorf("unexpected diffResult: %+v", got)
		}
		if got.From != "2024-12-19T03:46:40Z" || got.To != "2024-12-19T04:46:40Z" {
			t.Errorf("unexpected endpoints: %+v", got)
		}
	})
}
