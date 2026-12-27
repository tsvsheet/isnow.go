package domain

import (
	"context"
	"time"

	isnow "github.com/tsvsheet/go-isnow"

	"github.com/tsvsheet/isnow.go/internal/app"
	"github.com/tsvsheet/isnow.go/internal/constants"
)

// Wait sleeps until the next occurrence of a pattern.
//
// Contract:
//   - W1: it returns nil at the next occurrence after the start of the wait.
//   - W2: if the occurrence is later than the timeout, it returns
//     [constants.ErrTimeout] at the end of the timeout. A timeout of 0 is no limit.
//   - W3: if there is no other occurrence, it returns [constants.ErrNoOccurrence] at
//     once.
//   - W4: if the context ends first, it returns the error of the context.
func Wait(ctx context.Context, env app.Env, p isnow.Pattern, timeout time.Duration) error {
	now := env.Now()
	next, ok, err := p.NextContext(ctx, now)
	if err != nil {
		return err
	}
	if !ok {
		return constants.ErrNoOccurrence
	}
	end := now.Add(timeout)
	if timeout == 0 || !next.After(end) {
		return env.Sleep.Until(ctx, env.Now, next)
	}
	if err := env.Sleep.Until(ctx, env.Now, end); err != nil {
		return err
	}
	return constants.ErrTimeout
}
