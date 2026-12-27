package command

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"

	"github.com/tsvsheet/isnow.go/internal/app"
	"github.com/tsvsheet/isnow.go/internal/server"
)

// serveCommand returns the command that starts the HTTP server.
func serveCommand(env app.Env) *cli.Command {
	return &cli.Command{
		Name:  "serve",
		Usage: "start the HTTP time server",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name: "addr", Value: ":8601", Sources: cli.EnvVars("ISNOW_ADDR"),
				Usage: "listen address",
			},
		},
		Action: func(ctx context.Context, c *cli.Command) error {
			zoned, err := inZone(env, c)
			if err != nil {
				return err
			}
			return serve(ctx, zoned, c)
		},
	}
}

// serve serves until the context ends.
func serve(ctx context.Context, env app.Env, c *cli.Command) error {
	if c.Args().Present() {
		return unexpected(c.Args())
	}
	listener, err := env.Listen(ctx, "tcp", c.String("addr"))
	if err != nil {
		return err
	}
	_, _ = fmt.Fprintf(env.Err, "isnow serving on %s\n", listener.Addr())
	return server.New(env.Now, env.Sleep).Serve(ctx, listener)
}
