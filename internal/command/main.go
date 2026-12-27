// Package command holds the command line of the program.
package command

import (
	"context"
	"errors"
	"fmt"

	isnow "github.com/tsvsheet/go-isnow"
	"github.com/urfave/cli/v3"

	"github.com/tsvsheet/isnow.go/internal/app"
	"github.com/tsvsheet/isnow.go/internal/constants"
)

// ExitCode is the exit code of the program.
type ExitCode int

const (
	// Holds is the answer "yes", or the success of a command.
	Holds ExitCode = iota
	// NotHolds is the answer "no" of the membership test.
	NotHolds
	// Invalid is a pattern or an argument that is not valid.
	Invalid
	// Failure is any other error.
	Failure
)

// Main runs the program and returns its exit code. It writes an error to env.Err. The
// answer "no" is not an error, so Main does not write it.
func Main(ctx context.Context, env app.Env, args []string) ExitCode {
	err := root(env).Run(ctx, args)
	if err != nil && !errors.Is(err, constants.ErrNotHolds) {
		_, _ = fmt.Fprintf(env.Err, "isnow: %v\n", err)
	}
	return exitCode(err)
}

// exitCode returns the exit code for an error.
func exitCode(err error) ExitCode {
	switch {
	case err == nil:
		return Holds
	case errors.Is(err, constants.ErrNotHolds):
		return NotHolds
	case isInvalid(err):
		return Invalid
	default:
		return Failure
	}
}

// isInvalid reports whether an error is about a pattern or an argument.
func isInvalid(err error) bool {
	for _, sentinel := range []error{
		isnow.ErrSyntax, isnow.ErrSymbol, isnow.ErrRange, isnow.ErrContext,
		constants.ErrArguments, constants.ErrBadTime, constants.ErrBadZone,
		constants.ErrMissingCommand, constants.ErrMissingShell, constants.ErrReadTab,
		constants.ErrUnsupportedShell, constants.ErrUsage,
	} {
		if errors.Is(err, sentinel) {
			return true
		}
	}
	// The library reports only an unknown help topic with an exit code of its own.
	var topic cli.ExitCoder
	return errors.As(err, &topic)
}
