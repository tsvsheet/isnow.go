// Package constants holds the errors of the program. The errors of the pattern
// language come from the go-isnow package.
package constants

import errs "github.com/gomatic/go-error"

const (
	// ErrArguments is the wrong number of arguments.
	ErrArguments errs.Const = "wrong arguments"
	// ErrBadTime is an instant that the program cannot read.
	ErrBadTime errs.Const = "invalid time"
	// ErrBadZone is an unknown IANA time zone.
	ErrBadZone errs.Const = "invalid time zone"
	// ErrJob is a scheduled command that failed.
	ErrJob errs.Const = "command failed"
	// ErrManPage is a man page that the program cannot write.
	ErrManPage errs.Const = "failed to render man page"
	// ErrMissingCommand is a schedule without a command.
	ErrMissingCommand errs.Const = "missing command"
	// ErrMissingShell is a completion request that names no shell.
	ErrMissingShell errs.Const = "missing shell"
	// ErrNegative is a number below zero where the program needs a count or a duration.
	ErrNegative errs.Const = "must not be negative"
	// ErrNoOccurrence is a pattern without another occurrence.
	ErrNoOccurrence errs.Const = "no occurrence"
	// ErrNotHolds is the answer "no" of the membership test.
	ErrNotHolds errs.Const = "isnow does not hold"
	// ErrReadTab is a nowtab file that the program cannot read.
	ErrReadTab errs.Const = "cannot read nowtab"
	// ErrTab is a nowtab line that is not a schedule.
	ErrTab errs.Const = "invalid nowtab line"
	// ErrTimeout is a wait that ended before the next occurrence.
	ErrTimeout errs.Const = "timed out"
	// ErrUnsupportedShell is a completion request for an unknown shell.
	ErrUnsupportedShell errs.Const = "unsupported shell"
	// ErrUsage is a flag that the program cannot read.
	ErrUsage errs.Const = "invalid usage"
)
