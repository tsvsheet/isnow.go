package domain_test

import (
	"bytes"
	"context"
	"errors"
	"maps"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	isnow "github.com/tsvsheet/go-isnow"

	"github.com/tsvsheet/isnow.go/internal/app"
	"github.com/tsvsheet/isnow.go/internal/constants"
	"github.com/tsvsheet/isnow.go/internal/domain"
)

// job is what a program of a test does.
type job struct {
	err  error
	took time.Duration
}

// record is the starts of each program, as minutes after the start of the test.
type record struct {
	jobs   map[app.Program]job
	starts map[app.Program][]int
	start  time.Time
	mu     sync.Mutex
}

// spawn records the start of a program and sleeps for as long as the program takes.
func (r *record) spawn(ctx context.Context, program app.Program, _ []string) error {
	r.mu.Lock()
	r.starts[program] = append(r.starts[program], int(time.Since(r.start).Minutes()))
	r.mu.Unlock()
	if err := app.NewSleeper(time.After)(ctx, r.jobs[program].took); err != nil {
		return err
	}
	return r.jobs[program].err
}

// run runs a nowtab for a time. It returns the starts of the programs, the text of the
// error stream, and the result.
func run(t *testing.T, tab domain.Nowtab, jobs map[app.Program]job, last time.Duration) (
	starts map[app.Program][]int, errText string, err error,
) {
	t.Helper()
	entries, err := tab.Entries()
	if err != nil {
		t.Fatal(err)
	}
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), last)
		defer cancel()
		var errs bytes.Buffer
		r := &record{jobs: jobs, starts: map[app.Program][]int{}, start: time.Now()}
		env := app.Env{Now: utc, Sleep: app.NewSleeper(time.After), Spawn: r.spawn, Err: &errs}
		err = domain.Run(ctx, env, entries)
		starts, errText = r.starts, errs.String()
	})
	return starts, errText, err
}

// check compares the starts of the programs.
func check(t *testing.T, got, want map[app.Program][]int) {
	t.Helper()
	if !maps.EqualFunc(got, want, slices.Equal[[]int]) {
		t.Fatalf("starts = %v, want %v", got, want)
	}
}

// R1: each entry with the same occurrence runs.
func TestRun_sameOccurrence(t *testing.T) {
	got, _, err := run(t, ":0+[30]  a\n:0+[30]  b\n:0  c\n", nil, 100*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	check(t, got, map[app.Program][]int{"a": {30, 60, 90}, "b": {30, 60, 90}, "c": {60}})
}

// R1: a long program does not delay another one. R2: it skips its own occurrences.
func TestRun_longProgram(t *testing.T) {
	got, _, err := run(
		t,
		":0+[10]  long\n:0+[10]  short\n",
		map[app.Program]job{"long": {took: 25 * time.Minute}},
		65*time.Minute,
	)
	if err != nil {
		t.Fatal(err)
	}
	check(t, got, map[app.Program][]int{"long": {10, 40}, "short": {10, 20, 30, 40, 50, 60}})
}

// R3: a program that fails does not end the schedule, and its error is not lost.
func TestRun_failure(t *testing.T) {
	jobs := map[app.Program]job{"bad": {err: errors.New("exit status 1")}}
	got, errText, err := run(t, ":0+[10]  bad\n:0+[10]  good\n", jobs, 25*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	check(t, got, map[app.Program][]int{"bad": {10, 20}, "good": {10, 20}})
	if want := "isnow: command failed: exit status 1: bad\n"; errText != strings.Repeat(want, 2) {
		t.Fatalf("errors = %q", errText)
	}
}

// R4: the end of the context ends a program that runs. That is not a failure.
func TestRun_canceled(t *testing.T) {
	got, errText, err := run(t, ":0+[10]  long\n", map[app.Program]job{"long": {took: time.Hour}}, 15*time.Minute)
	if err != nil || errText != "" {
		t.Fatalf("Run = %v, errors = %q", err, errText)
	}
	check(t, got, map[app.Program][]int{"long": {10}})
}

// R5: the schedule ends after the last occurrence of the last entry.
func TestRun_noOccurrence(t *testing.T) {
	got, _, err := run(t, "2000/1/1 1  a\n2000/1/1 2  b\n12 <1999  c\n", nil, 48*time.Hour)
	if !errors.Is(err, constants.ErrNoOccurrence) {
		t.Fatalf("Run = %v", err)
	}
	check(t, got, map[app.Program][]int{"a": {60}, "b": {120}})
}

func TestRun_arguments(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
		defer cancel()
		var got []string
		env := app.Env{
			Now:   utc,
			Sleep: app.NewSleeper(time.After),
			Spawn: func(_ context.Context, p app.Program, args []string) error {
				got = append(append(got, string(p)), args...)
				return nil
			},
		}
		entry := domain.Entry{Pattern: parse(t, isnow.PatternText("*")), Program: "echo", Args: []string{"a b", "c"}}
		if err := domain.Run(ctx, env, []domain.Entry{entry}); err != nil {
			t.Fatal(err)
		}
		if strings.Join(got, "|") != "echo|a b|c" {
			t.Fatalf("ran %q", got)
		}
	})
}
