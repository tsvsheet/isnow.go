package command

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"

	"github.com/tsvsheet/isnow.go/internal/app"
	"github.com/tsvsheet/isnow.go/internal/constants"
)

// testCommand returns the membership test. Its exit code is the answer.
func testCommand(env app.Env) *cli.Command {
	return &cli.Command{
		ArgsUsage: argIsnow,
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name: "at", Value: "", Sources: cli.EnvVars("ISNOW_AT"), Local: true,
				Usage: "instant (RFC 3339); default now",
			},
			tzFlag(),
			&cli.BoolFlag{
				Name: "explain", Value: false, Sources: cli.EnvVars("ISNOW_EXPLAIN"), Local: true,
				Usage: "print the canonical form and verdict",
			},
		},
		Action: func(_ context.Context, c *cli.Command) error { return test(env, c) },
	}
}

// test returns [constants.ErrNotHolds] if the pattern does not hold.
func test(env app.Env, c *cli.Command) error {
	p, err := pattern(c)
	if err != nil {
		return err
	}
	at, err := instant(env, c, "at")
	if err != nil {
		return err
	}
	holds := p.Holds(at)
	if c.Bool("explain") {
		if _, err := fmt.Fprintf(env.Out, "%s\n%t\n", p.Canonical(), holds); err != nil {
			return err
		}
	}
	if !holds {
		return constants.ErrNotHolds
	}
	return nil
}
