package command

import (
	"context"
	"fmt"

	isnow "github.com/tsvsheet/go-isnow"
	"github.com/urfave/cli/v3"

	"github.com/tsvsheet/isnow.go/internal/app"
	"github.com/tsvsheet/isnow.go/internal/domain"
)

// canonCommand returns the command that prints the canonical form of a pattern.
func canonCommand(env app.Env) *cli.Command {
	return &cli.Command{
		Name:      "canon",
		Usage:     "print the canonical form",
		ArgsUsage: argIsnow,
		Action: func(_ context.Context, c *cli.Command) error {
			p, err := pattern(c)
			if err != nil {
				return err
			}
			return printCanonical(env, p)
		},
	}
}

// explainCommand returns the command that prints the canonical form of a pattern and
// its meaning in English.
func explainCommand(env app.Env) *cli.Command {
	return &cli.Command{
		Name:      "explain",
		Usage:     "print the canonical form and an English description",
		ArgsUsage: argIsnow,
		Action: func(_ context.Context, c *cli.Command) error {
			p, err := pattern(c)
			if err != nil {
				return err
			}
			_, err = fmt.Fprintf(env.Out, "%s\n%s\n", p.Canonical(), p.Explain())
			return err
		},
	}
}

// buildCommand returns the command that builds a pattern from its fields.
func buildCommand(env app.Env) *cli.Command {
	names := []flagName{"year", "month", "day", "weekday", "hour", "minute", "second", "since", "until"}
	flags := make([]cli.Flag, len(names))
	for i, name := range names {
		flags[i] = fieldFlag(name)
	}
	return &cli.Command{
		Name:   "build",
		Usage:  "compose an isnow from field values",
		Flags:  flags,
		Action: func(_ context.Context, c *cli.Command) error { return build(env, c) },
	}
}

// build prints the canonical form of the pattern that the field flags describe.
func build(env app.Env, c *cli.Command) error {
	if c.Args().Present() {
		return unexpected(c.Args())
	}
	field := func(name flagName) domain.Field { return domain.Field(c.String(name)) }
	p, err := isnow.Parse(domain.Fields{
		Year: field("year"), Month: field("month"), Day: field("day"),
		Weekday: field("weekday"),
		Hour:    field("hour"), Minute: field("minute"), Second: field("second"),
		Since: field("since"), Until: field("until"),
	}.Pattern())
	if err != nil {
		return err
	}
	return printCanonical(env, p)
}

// printCanonical prints the canonical form of a pattern.
func printCanonical(env app.Env, p isnow.Pattern) error {
	_, err := fmt.Fprintln(env.Out, p.Canonical())
	return err
}
