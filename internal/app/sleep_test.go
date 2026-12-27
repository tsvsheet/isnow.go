package app_test

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/tsvsheet/isnow.go/internal/app"
)

func TestSleeper_Until(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		when := start.Add(3*time.Hour + time.Second)
		if err := app.NewSleeper(time.After).Until(t.Context(), time.Now, when); err != nil {
			t.Fatal(err)
		}
		if !time.Now().Equal(when) {
			t.Fatalf("woke at %v, want %v", time.Now(), when)
		}
	})
}

func TestSleeper_Until_past(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		for _, when := range []time.Time{start, start.Add(-time.Hour)} {
			if err := app.NewSleeper(time.After).Until(t.Context(), time.Now, when); err != nil {
				t.Fatal(err)
			}
		}
		if !time.Now().Equal(start) {
			t.Fatalf("slept %v", time.Since(start))
		}
	})
}

// The clock of a computer that slept is far ahead of its timers. S2: Until sees it
// within a minute.
func TestSleeper_Until_clockMoves(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		jump := 8 * time.Hour
		clock := func() time.Time {
			if time.Since(start) >= 90*time.Second {
				return time.Now().Add(jump)
			}
			return time.Now()
		}
		if err := app.NewSleeper(time.After).Until(t.Context(), clock, start.Add(jump)); err != nil {
			t.Fatal(err)
		}
		if got := time.Since(start); got != 2*time.Minute {
			t.Fatalf("slept %v after the clock moved, want 2m", got)
		}
	})
}

// S1: a clock that goes back does not end the sleep too soon.
func TestSleeper_Until_clockGoesBack(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		clock := func() time.Time {
			if time.Since(start) >= time.Minute {
				return time.Now().Add(-time.Hour)
			}
			return time.Now()
		}
		if err := app.NewSleeper(time.After).Until(t.Context(), clock, start.Add(2*time.Minute)); err != nil {
			t.Fatal(err)
		}
		if got := time.Since(start); got != time.Hour+2*time.Minute {
			t.Fatalf("slept %v, want 1h2m", got)
		}
	})
}

func TestSleeper_Until_canceled(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
		defer cancel()
		start := time.Now()
		err := app.NewSleeper(time.After).Until(ctx, time.Now, start.Add(time.Hour))
		if !errors.Is(err, context.DeadlineExceeded) || time.Since(start) != 90*time.Second {
			t.Fatalf("Until = %v after %v", err, time.Since(start))
		}
	})
}
