package command

import (
	"context"
	"fmt"
	"time"

	"github.com/urfave/cli/v3"

	"github.com/tsvsheet/isnow.go/internal/app"
	"github.com/tsvsheet/isnow.go/internal/domain"
)

// commandName is the name of a subcommand.
type commandName = string

// occurrencesCommand returns the command that prints the occurrences of a search, one
// on each line.
func occurrencesCommand(env app.Env, name commandName, search domain.Search) *cli.Command {
	return &cli.Command{
		Name:      name,
		Usage:     "print the " + name + " occurrences",
		ArgsUsage: argIsnow,
		Flags: []cli.Flag{
			&cli.UintFlag{
				Name: "count", Aliases: []string{"n"}, Value: 1, Sources: cli.EnvVars("ISNOW_COUNT"),
				Usage: "how many",
			},
			&cli.StringFlag{
				Name: "from", Value: "", Sources: cli.EnvVars("ISNOW_FROM"),
				Usage: "instant (RFC 3339); default now",
			},
		},
		Action: func(ctx context.Context, c *cli.Command) error { return occurrences(ctx, env, c, search) },
	}
}

// occurrences prints each occurrence as soon as the search finds it.
func occurrences(ctx context.Context, env app.Env, c *cli.Command, search domain.Search) error {
	p, err := pattern(c)
	if err != nil {
		return err
	}
	from, err := instant(env, c, "from")
	if err != nil {
		return err
	}
	walk := domain.Walk{Search: search, Pattern: p, From: from, Count: c.Uint("count")}
	for at, err := range walk.Occurrences(ctx) {
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintln(env.Out, at.Format(time.RFC3339)); err != nil {
			return err
		}
	}
	return nil
}
