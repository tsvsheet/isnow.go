package app

import (
	"context"
	"time"
)

// longestNap is the longest time that Until sleeps before it reads the clock again.
const longestNap = time.Minute

// Sleeper waits for a duration. If the context ends first, it returns the error of
// the context.
type Sleeper func(ctx context.Context, d time.Duration) error

// NewSleeper returns a sleeper that waits for the channel of after, such as
// [time.After].
func NewSleeper(after func(time.Duration) <-chan time.Time) Sleeper {
	return func(ctx context.Context, d time.Duration) error {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-after(d):
			return nil
		}
	}
}

// Until sleeps until the clock reaches an instant.
//
// Contract:
//   - S1: it returns nil only if the clock shows the instant or a later one.
//   - S2: it reads the clock at least once each minute.
//   - S3: if the context ends first, it returns the error of the context.
//
// Why: a timer stands still while the computer sleeps, and it does not follow a clock
// that someone sets. One long sleep would then end at the wrong time.
func (s Sleeper) Until(ctx context.Context, now Clock, when time.Time) error {
	for left := when.Sub(now()); left > 0; left = when.Sub(now()) {
		if err := s(ctx, min(left, longestNap)); err != nil {
			return err
		}
	}
	return nil
}
