// Package domain holds the logic of the commands: occurrences, waits, schedules, and
// the builder of a pattern.
package domain

import (
	"context"
	"iter"
	"time"

	isnow "github.com/tsvsheet/go-isnow"
)

// Search finds the occurrence of a pattern next to an instant. It is [Next] or [Prev].
type Search func(ctx context.Context, p isnow.Pattern, from time.Time) (time.Time, bool, error)

// Next finds the first occurrence after an instant.
func Next(ctx context.Context, p isnow.Pattern, from time.Time) (time.Time, bool, error) {
	return p.NextContext(ctx, from)
}

// Prev finds the last occurrence before an instant.
func Prev(ctx context.Context, p isnow.Pattern, from time.Time) (time.Time, bool, error) {
	return p.PrevContext(ctx, from)
}

// Walk goes from one occurrence of a pattern to the next.
type Walk struct {
	From    time.Time
	Search  Search
	Pattern isnow.Pattern
	Count   uint
}

// Occurrences returns the occurrences of a walk.
//
// Contract:
//   - O1: the first occurrence is next to From. Each other one is next to the one
//     before it.
//   - O2: it ends after Count occurrences, or after the last one.
//   - O3: if a search fails, it yields the error and ends.
func (w Walk) Occurrences(ctx context.Context) iter.Seq2[time.Time, error] {
	return func(yield func(time.Time, error) bool) {
		at := w.From
		for range w.Count {
			next, ok, err := w.Search(ctx, w.Pattern, at)
			if (!ok && err == nil) || !yield(next, err) || err != nil {
				return
			}
			at = next
		}
	}
}
