package command

import (
	"context"
	"os"
	"time"

	isnow "github.com/tsvsheet/go-isnow"
	"github.com/urfave/cli/v3"

	"github.com/tsvsheet/isnow.go/internal/app"
	"github.com/tsvsheet/isnow.go/internal/constants"
	"github.com/tsvsheet/isnow.go/internal/domain"
)

// waitCommand returns the command that waits for the next occurrence.
func waitCommand(env app.Env) *cli.Command {
	return &cli.Command{
		Name:      "wait",
		Usage:     "block until the next occurrence",
		ArgsUsage: argIsnow,
		Flags: []cli.Flag{
			&cli.DurationFlag{
				Name: "timeout", Value: 0, Sources: cli.EnvVars("ISNOW_TIMEOUT"),
				Usage: "give up after this long (0 = never)", Validator: notNegative,
			},
		},
		Action: func(ctx context.Context, c *cli.Command) error {
			p, err := pattern(c)
			if err != nil {
				return err
			}
			zoned, err := inZone(env, c)
			if err != nil {
				return err
			}
			return domain.Wait(ctx, zoned, p, c.Duration("timeout"))
		},
	}
}

// notNegative rejects a duration below zero.
func notNegative(d time.Duration) error {
	if d < 0 {
		return constants.ErrNegative.With(nil, d)
	}
	return nil
}

// runCommand returns the command that runs a program, or the programs of a nowtab, at
// each occurrence.
func runCommand(env app.Env) *cli.Command {
	return &cli.Command{
		Name:      "run",
		Usage:     "run a command at each occurrence (cron-superset)",
		ArgsUsage: "<isnow> -- CMD [ARG…]   |   --tab FILE",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name: "tab", Value: "", Sources: cli.EnvVars("ISNOW_TAB"),
				Usage: "a nowtab file of <isnow>  <command> lines, with a tab or two spaces between them",
			},
		},
		Action: func(ctx context.Context, c *cli.Command) error {
			zoned, err := inZone(env, c)
			if err != nil {
				return err
			}
			entries, err := entries(c)
			if err != nil {
				return err
			}
			return domain.Run(ctx, zoned, entries)
		},
	}
}

// entries returns the entries of the nowtab, or the entry that the arguments describe.
func entries(c *cli.Command) ([]domain.Entry, error) {
	tab := c.String("tab")
	if tab == "" {
		return entry(c.Args())
	}
	if c.Args().Present() {
		return nil, unexpected(c.Args())
	}
	text, err := os.ReadFile(tab)
	if err != nil {
		return nil, constants.ErrReadTab.With(err)
	}
	return domain.Nowtab(text).Entries()
}

// entry returns the entry of a pattern and the command after it.
func entry(args cli.Args) ([]domain.Entry, error) {
	if args.Len() < 2 {
		return nil, constants.ErrMissingCommand
	}
	p, err := isnow.Parse(isnow.PatternText(args.First()))
	if err != nil {
		return nil, err
	}
	return []domain.Entry{{Pattern: p, Program: app.Program(args.Get(1)), Args: args.Slice()[2:]}}, nil
}
