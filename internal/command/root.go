package command

import (
	"context"

	"github.com/urfave/cli/v3"

	"github.com/tsvsheet/isnow.go/internal/app"
	"github.com/tsvsheet/isnow.go/internal/constants"
	"github.com/tsvsheet/isnow.go/internal/domain"
)

// root returns the command tree. The root command is the membership test.
func root(env app.Env) *cli.Command {
	cmd := testCommand(env)
	cmd.Name = "isnow"
	cmd.Version = env.Version
	cmd.Usage = "match instants against isnow date/time patterns"
	cmd.Description = "isnow tests, derives, explains, schedules, and serves isnow patterns."
	cmd.EnableShellCompletion = true
	cmd.ShellCompletionCommandName = builtinCompletionName
	cmd.Writer = env.Out
	cmd.ErrWriter = env.Err
	cmd.OnUsageError = usageError
	// The caller reports an error, so the library must not.
	cmd.ExitErrHandler = func(context.Context, *cli.Command, error) {}
	cmd.Commands = []*cli.Command{
		occurrencesCommand(env, "next", domain.Next),
		occurrencesCommand(env, "prev", domain.Prev),
		canonCommand(env),
		explainCommand(env),
		waitCommand(env),
		runCommand(env),
		buildCommand(env),
		serveCommand(env),
		completionCommand(),
		manCommand(),
	}
	for _, sub := range cmd.Commands {
		sub.OnUsageError = usageError
	}
	return cmd
}

// usageError marks an error of the flags as an invalid argument.
func usageError(_ context.Context, _ *cli.Command, err error, _ bool) error {
	return constants.ErrUsage.With(err)
}
