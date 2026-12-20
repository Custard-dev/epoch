package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"runtime/debug"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata"
)

var version string

func resolveVersion() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return "dev"
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr, stdinIsPiped(), time.Now(), time.Local))
}

func stdinIsPiped() bool {
	info, err := os.Stdin.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice == 0
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer, piped bool, now time.Time, loc *time.Location) int {
	fs := flag.NewFlagSet("epoch", flag.ContinueOnError)
	fs.SetOutput(stderr)

	asJSON := fs.Bool("json", false, "print output as JSON array (or object with -diff)")
	asMS := fs.Bool("ms", false, "print Unix time in milliseconds")
	asUTC := fs.Bool("utc", false, "format datetime output in UTC")
	tzName := fs.String("tz", "", "format datetime output in IANA timezone (e.g. Asia/Tokyo)")
	asDiff := fs.Bool("diff", false, "print duration between two timestamps")
	showVersion := fs.Bool("version", false, "print version")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}

	if *showVersion {
		fmt.Fprintln(stdout, resolveVersion())
		return 0
	}

	if *asUTC && *tzName != "" {
		fmt.Fprintln(stderr, "epoch: -utc and -tz cannot be used together")
		return 2
	}

	if loc == nil {
		loc = time.Local
	}
	outLoc := loc
	if *asUTC {
		outLoc = time.UTC
	} else if *tzName != "" {
		tz := strings.TrimSpace(*tzName)
		if tz == "" {
			fmt.Fprintf(stderr, "epoch: invalid timezone %q\n", *tzName)
			return 2
		}
		tzLoc, err := time.LoadLocation(tz)
		if err != nil {
			fmt.Fprintf(stderr, "epoch: invalid timezone %q: %v\n", tz, err)
			return 2
		}
		outLoc = tzLoc
	}

	var inputs []string
	if fs.NArg() > 0 {
		inputs = fs.Args()
	} else if piped {
		scanner := bufio.NewScanner(stdin)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line != "" {
				inputs = append(inputs, line)
			}
		}
		if err := scanner.Err(); err != nil {
			fmt.Fprintf(stderr, "epoch: %v\n", err)
			return 1
		}
	}

	if *asDiff {
		return runDiff(inputs, stdout, stderr, loc, outLoc, *asJSON, *asMS)
	}

	if len(inputs) == 0 {
		res := newResult("", "", now, outLoc)
		if err := printResults([]Result{res}, stdout, *asJSON, *asMS); err != nil {
			fmt.Fprintf(stderr, "epoch: %v\n", err)
			return 1
		}
		return 0
	}

	results := make([]Result, 0, len(inputs))
	exitCode := 0
	for _, in := range inputs {
		t, unit, err := Parse(in, loc)
		if err != nil {
			fmt.Fprintf(stderr, "epoch: %v\n", err)
			exitCode = 1
			continue
		}
		results = append(results, newResult(strings.TrimSpace(in), unit, t, outLoc))
	}

	if len(results) > 0 {
		if err := printResults(results, stdout, *asJSON, *asMS); err != nil {
			fmt.Fprintf(stderr, "epoch: %v\n", err)
			return 1
		}
	}
	return exitCode
}

type diffResult struct {
	From         string  `json:"from"`
	To           string  `json:"to"`
	Duration     string  `json:"duration"`
	Seconds      float64 `json:"seconds"`
	Milliseconds int64   `json:"milliseconds"`
}

func runDiff(inputs []string, stdout, stderr io.Writer, parseLoc, outLoc *time.Location, asJSON, asMS bool) int {
	if len(inputs) != 2 {
		fmt.Fprintln(stderr, "epoch: -diff requires exactly 2 timestamps")
		return 2
	}
	t1, _, err := Parse(inputs[0], parseLoc)
	if err != nil {
		fmt.Fprintf(stderr, "epoch: %v\n", err)
		return 1
	}
	t2, _, err := Parse(inputs[1], parseLoc)
	if err != nil {
		fmt.Fprintf(stderr, "epoch: %v\n", err)
		return 1
	}
	d := t2.Sub(t1)
	if asJSON {
		err = json.NewEncoder(stdout).Encode(diffResult{
			From:         t1.In(outLoc).Format(time.RFC3339Nano),
			To:           t2.In(outLoc).Format(time.RFC3339Nano),
			Duration:     d.String(),
			Seconds:      d.Seconds(),
			Milliseconds: d.Milliseconds(),
		})
	} else if asMS {
		_, err = fmt.Fprintf(stdout, "%s\tmilliseconds=%d\n", d, d.Milliseconds())
	} else {
		_, err = fmt.Fprintf(stdout, "%s\tseconds=%s\n", d, strconv.FormatFloat(d.Seconds(), 'f', -1, 64))
	}
	if err != nil {
		fmt.Fprintf(stderr, "epoch: %v\n", err)
		return 1
	}
	return 0
}

func printResults(results []Result, w io.Writer, asJSON, asMS bool) error {
	if asJSON {
		return json.NewEncoder(w).Encode(results)
	}

	for _, r := range results {
		unix, label := r.Unix, "unix"
		if asMS {
			unix, label = r.UnixMilli, "unix_ms"
		}
		if r.Local == r.UTC {
			fmt.Fprintf(w, "%s\t%s=%d\n", r.Local, label, unix)
		} else {
			fmt.Fprintf(w, "%s\t%s\t%s=%d\n", r.Local, r.UTC, label, unix)
		}
	}
	return nil
}
