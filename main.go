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

	asJSON := fs.Bool("json", false, "print output as JSON array")
	asMS := fs.Bool("ms", false, "print Unix time in milliseconds")
	asUTC := fs.Bool("utc", false, "format datetime output in UTC")
	tzName := fs.String("tz", "", "format datetime output in IANA timezone (e.g. Asia/Tokyo)")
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
