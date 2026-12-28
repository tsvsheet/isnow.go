package command

import (
	"bytes"
	"context"
	"errors"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/tsvsheet/isnow.go/internal/app"
)

// result is the outcome of one call of the program.
type result struct {
	out, err string
	code     ExitCode
}

// environment returns a runtime whose clock shows 05:00 on 2026-07-14, a Tuesday.
func environment(out, errOut *bytes.Buffer) app.Env {
	return app.Env{
		Now:     func() time.Time { return time.Date(2026, 7, 14, 5, 0, 0, 0, time.UTC) },
		Sleep:   app.NewSleeper(time.After),
		Spawn:   app.NewSpawner(exec.CommandContext, out, errOut),
		Listen:  new(net.ListenConfig).Listen,
		Out:     out,
		Err:     errOut,
		Version: "1.2.3",
	}
}

// call runs the program with arguments.
func call(t *testing.T, args ...string) result {
	t.Helper()
	var out, errOut bytes.Buffer
	code := Main(t.Context(), environment(&out, &errOut), append([]string{"isnow"}, args...))
	return result{out: out.String(), err: errOut.String(), code: code}
}

func TestMain_output(t *testing.T) {
	for name, c := range map[string]struct {
		args string
		out  string
		code ExitCode
	}{
		"holds":              {"6|--at|2026-07-14T06:00:00Z", "", Holds},
		"holds now":          {"5|--tz|UTC", "", Holds},
		"does not hold":      {"6|--tz|UTC", "", NotHolds},
		"zone":               {"1|--tz|America/New_York", "", Holds},
		"at in the zone":     {"6|--at|2026-07-14 06:00:00|--tz|Asia/Tokyo", "", Holds},
		"explain":            {"6|--explain|--tz|UTC", "*/*/* * 06:00:00\nfalse\n", NotHolds},
		"explain holds":      {"--explain|5|--tz|UTC", "*/*/* * 05:00:00\ntrue\n", Holds},
		"next":               {"next|6|--tz|UTC", "2026-07-14T06:00:00Z\n", Holds},
		"next two":           {"next|6|-n|2|--from|2026-07-14T07:00:00Z", "2026-07-15T06:00:00Z\n2026-07-16T06:00:00Z\n", Holds},
		"next none":          {"next|6|--count|0", "", Holds},
		"next past the last": {"next|6 <2016", "", Holds},
		"zone before next":   {"--tz|Asia/Tokyo|next|6|--from|2026-07-14", "2026-07-14T06:00:00+09:00\n", Holds},
		"prev":               {"prev|6|--tz|UTC", "2026-07-13T06:00:00Z\n", Holds},
		"canon":              {"canon|/1 18", "*/*/01 * 18:00:00\n", Holds},
		"explain command":    {"explain|M,W,F noon", "*/*/* Monday,Wednesday,Friday 12:00:00\nholds at 12:00:00 on Monday,Wednesday,Friday\n", Holds},
		"build":              {"build|--weekday|M,W,F|--hour|12", "*/*/* Monday,Wednesday,Friday 12:00:00\n", Holds},
		"build all": {
			"build|--year|2026|--month|7|--day|1-7|--weekday|3|--hour|1|--minute|2|--second|3|--since|2011|--until|2030",
			"2026/07/01-07 Tuesday 01:02:03 >=2011/*/* * *:*:* <=2030/*/* * *:*:*\n", Holds,
		},
		"version": {"--version", "isnow version 1.2.3\n", Holds},
	} {
		t.Run(name, func(t *testing.T) {
			got := call(t, strings.Split(c.args, "|")...)
			if got.code != c.code || got.out != c.out || got.err != "" {
				t.Fatalf("got %+v, want %q and code %d", got, c.out, c.code)
			}
		})
	}
}

// An invalid argument has the exit code 2 and a message, and no output.
func TestMain_invalid(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing")
	bad := filepath.Join(t.TempDir(), "bad")
	if err := os.WriteFile(bad, []byte("# one\n\n6  true\n25  false\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for args, want := range map[string]string{
		"":                           "one isnow argument is required",
		"M,W,F|noon":                 "put quotes around",
		"25":                         "isnow: range",
		"6|--at|noon":                "invalid time: noon",
		"6|--tz|Bogus/Zone":          "invalid time zone",
		"6|--bogus":                  "invalid usage",
		"next":                       "one isnow argument is required",
		"next|25":                    "range",
		"next|6|--from|noon":         "invalid time: noon",
		"next|6|-n|-5":               "invalid usage",
		"next|6|--at|2026-07-14":     "invalid usage",
		"prev|M|noon":                "put quotes around",
		"canon":                      "one isnow argument is required",
		"explain|bogus":              "symbol",
		"build|--hour|25":            "range",
		"build|M":                    "unexpected M",
		"wait":                       "one isnow argument is required",
		"wait|6|--tz|Bogus/Zone":     "invalid time zone",
		"wait|6|--timeout|-5s":       "must not be negative",
		"run|6":                      "missing command",
		"run|25|true":                "range",
		"run|6|--tz|Bogus/Zone|true": "invalid time zone",
		"run|--tab|" + missing:       "cannot read nowtab",
		"run|--tab|" + bad:           "invalid nowtab line: range: line 4",
		"run|--tab|x|6|true":         "unexpected 6",
		"serve|now":                  "unexpected now",
		"serve|--tz|Bogus/Zone":      "invalid time zone",
		"completion":                 "missing shell",
		"completion|powershell":      "unsupported shell: powershell",
		"help|bogus":                 "No help topic",
	} {
		t.Run(args, func(t *testing.T) {
			var list []string
			if args != "" {
				list = strings.Split(args, "|")
			}
			got := call(t, list...)
			if got.code != Invalid || !strings.Contains(got.err, want) || !strings.HasPrefix(got.err, "isnow: ") ||
				got.out != "" {
				t.Fatalf("got %+v, want code 2 and %q", got, want)
			}
		})
	}
}

// fullDisk is a stream that takes n writes and then fails.
type fullDisk struct{ left int }

// errFull is the error of a full disk.
var errFull = errors.New(noSpace)

// noSpace is the text of errFull.
const noSpace = "no space left on device"

func (d *fullDisk) Write(b []byte) (int, error) {
	if d.left--; d.left < 0 {
		return 0, errFull
	}
	return len(b), nil
}

// A result that the program cannot write is a failure.
func TestMain_writeError(t *testing.T) {
	for _, args := range []string{"5|--explain|--tz|UTC", "next|6|-n|3", "canon|6", "explain|6", "build", "man"} {
		t.Run(args, func(t *testing.T) {
			var errOut bytes.Buffer
			env := environment(nil, &errOut)
			env.Out = &fullDisk{}
			code := Main(t.Context(), env, append([]string{"isnow"}, strings.Split(args, "|")...))
			if code != Failure || !strings.Contains(errOut.String(), noSpace) {
				t.Fatalf("code %d, errors %q", code, errOut.String())
			}
		})
	}
}

func TestMain_searchCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	var out, errOut bytes.Buffer
	code := Main(ctx, environment(&out, &errOut), []string{"isnow", "next", "6"})
	if code != Failure || !strings.Contains(errOut.String(), "context canceled") {
		t.Fatalf("code %d, errors %q", code, errOut.String())
	}
}

// The clock of a synctest bubble starts at midnight on 2000-01-01.
func TestMain_schedule(t *testing.T) {
	const day = 24*time.Hour - time.Second // no occurrence is at the end of the test
	tab := filepath.Join(t.TempDir(), "nowtab")
	if err := os.WriteFile(tab, []byte("# jobs\n:0+[10]  tick  tab\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string]struct {
		args  string
		ran   string
		err   string
		code  ExitCode
		slept time.Duration
	}{
		"wait":              {"wait|6|--tz|UTC", "", "", Holds, 6 * time.Hour},
		"wait in a zone":    {"wait|6|--tz|Asia/Tokyo", "", "", Holds, 21 * time.Hour},
		"wait for ever":     {"wait|6|--tz|UTC|--timeout|0s", "", "", Holds, 6 * time.Hour},
		"wait with timeout": {"wait|6|--tz|UTC|--timeout|1m", "", "isnow: timed out\n", Failure, time.Minute},
		"run":               {"run|6|--tz|UTC|--|tick|-x|a b", "tick -x a b;", "", Holds, day},
		"run in a zone":     {"run|2000/1/1 10|--tz|Asia/Tokyo|tick", "tick;", "isnow: no occurrence\n", Failure, time.Hour},
		"run a nowtab":      {"run|--tab|" + tab + "|--tz|UTC", strings.Repeat("tick tab;", 24*6-1), "", Holds, day},
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithTimeout(t.Context(), day)
				defer cancel()
				start := time.Now()
				var out, errOut bytes.Buffer
				env := environment(&out, &errOut)
				env.Now = time.Now
				env.Spawn = func(_ context.Context, p app.Program, args []string) error {
					_, err := out.WriteString(strings.Join(append([]string{string(p)}, args...), " ") + ";")
					return err
				}
				code := Main(ctx, env, append([]string{"isnow"}, strings.Split(c.args, "|")...))
				if code != c.code || out.String() != c.ran || errOut.String() != c.err || time.Since(start) != c.slept {
					t.Fatalf(
						"code %d after %v, ran %q, errors %q",
						code,
						time.Since(start),
						out.String(),
						errOut.String(),
					)
				}
			})
		})
	}
}
