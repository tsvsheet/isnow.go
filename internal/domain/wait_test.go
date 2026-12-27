package domain_test

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	isnow "github.com/tsvsheet/go-isnow"

	"github.com/tsvsheet/isnow.go/internal/app"
	"github.com/tsvsheet/isnow.go/internal/constants"
	"github.com/tsvsheet/isnow.go/internal/domain"
)

// utc is the clock of a test, in a zone that does not depend on the computer. The
// clock of a synctest bubble starts at midnight on 2000-01-01.
func utc() time.Time { return time.Now().UTC() }

func TestWait(t *testing.T) {
	for name, c := range map[string]struct {
		want    error
		pattern isnow.PatternText
		timeout time.Duration
		slept   time.Duration
	}{
		"W1 the next occurrence":  {nil, "6", 0, 6 * time.Hour},
		"W1 not the present one":  {nil, "0", 0, 24 * time.Hour},
		"W1 before the timeout":   {nil, "6", 7 * time.Hour, 6 * time.Hour},
		"W1 at the timeout":       {nil, "6", 6 * time.Hour, 6 * time.Hour},
		"W2 after the timeout":    {constants.ErrTimeout, "6", 90 * time.Second, 90 * time.Second},
		"W3 no other occurrence":  {constants.ErrNoOccurrence, "12 <1999", 0, 0},
		"W3 also with a timeout":  {constants.ErrNoOccurrence, "12 <1999", time.Hour, 0},
		"W4 the context ends":     {context.DeadlineExceeded, "2/1 0", 0, 48 * time.Hour},
		"W4 it ends in a timeout": {context.DeadlineExceeded, "2/1 0", 72 * time.Hour, 48 * time.Hour},
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithTimeout(t.Context(), 48*time.Hour)
				defer cancel()
				start := time.Now()
				env := app.Env{Now: utc, Sleep: app.NewSleeper(time.After)}
				err := domain.Wait(ctx, env, parse(t, c.pattern), c.timeout)
				if !errors.Is(err, c.want) || time.Since(start) != c.slept {
					t.Fatalf("Wait = %v after %v, want %v after %v", err, time.Since(start), c.want, c.slept)
				}
			})
		})
	}
}

func TestWait_canceled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	env := app.Env{Now: utc, Sleep: app.NewSleeper(time.After)}
	if err := domain.Wait(ctx, env, parse(t, "6"), 0); !errors.Is(err, context.Canceled) {
		t.Fatalf("Wait = %v", err)
	}
}
