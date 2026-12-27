package domain

import (
	"context"
	"fmt"
	"sync"

	isnow "github.com/tsvsheet/go-isnow"

	"github.com/tsvsheet/isnow.go/internal/app"
	"github.com/tsvsheet/isnow.go/internal/constants"
)

// Entry is a program with the pattern that says when to run it.
type Entry struct {
	Program app.Program
	Args    []string
	Pattern isnow.Pattern
}

// Run runs the program of each entry at each occurrence of its pattern.
//
// Contract:
//   - R1: the entries do not wait for each other. Two entries with the same occurrence
//     both run.
//   - R2: an entry does not overlap itself. It skips the occurrences that pass while
//     its program runs.
//   - R3: a program that fails does not end the schedule. Run writes its error.
//   - R4: Run returns nil when the context ends, after the end of the programs that
//     still run.
//   - R5: Run returns [constants.ErrNoOccurrence] when no entry has another occurrence.
func Run(ctx context.Context, env app.Env, entries []Entry) error {
	failures := make(chan error)
	var group sync.WaitGroup
	for _, entry := range entries {
		group.Go(func() { entry.follow(ctx, env, failures) })
	}
	go func() {
		group.Wait()
		close(failures)
	}()
	for err := range failures {
		_, _ = fmt.Fprintf(env.Err, "isnow: %v\n", err)
	}
	select {
	case <-ctx.Done():
		return nil
	default:
		return constants.ErrNoOccurrence
	}
}

// follow runs the program at each occurrence until there is none or the context ends.
func (e Entry) follow(ctx context.Context, env app.Env, failures chan<- error) {
	for Wait(ctx, env, e.Pattern, 0) == nil {
		err := env.Spawn(ctx, e.Program, e.Args)
		if err != nil && ctx.Err() == nil {
			failures <- constants.ErrJob.With(err, e.Program)
		}
	}
}
