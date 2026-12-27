package command

import (
	"context"
	"slices"
	"strings"

	"github.com/urfave/cli/v3"

	"github.com/tsvsheet/isnow.go/internal/constants"
)

// builtinCompletionName renames urfave/cli's auto-added (hidden)
// shell-completion command so it does not collide with this repo's own visible
// `completion` command. EnableShellCompletion still drives on-the-fly <TAB>
// completion; the renamed built-in only supplies the per-shell script
// templates the `completion` command delegates to.
const builtinCompletionName = "__completion"

// shellName is the name of a shell.
type shellName string

// completionScript writes the completion script for a shell with the templates of the
// library.
func completionScript(ctx context.Context, root *cli.Command, shell shellName) error {
	supported := []string{"bash", "zsh", "fish"}
	if shell == "" {
		return constants.ErrMissingShell.With(nil, "supported", strings.Join(supported, ", "))
	}
	if !slices.Contains(supported, string(shell)) {
		return constants.ErrUnsupportedShell.With(nil, shell, "supported", strings.Join(supported, ", "))
	}
	script := root.Command(builtinCompletionName).Command(string(shell))
	return script.Action(ctx, script)
}

// completionCommand builds the `completion` command: it prints the shell
// completion script for the requested shell so a user can source it.
func completionCommand() *cli.Command {
	return &cli.Command{
		Name:      "completion",
		Usage:     "print a shell completion script for bash, zsh, or fish",
		ArgsUsage: "<shell>",
		Action: func(ctx context.Context, c *cli.Command) error {
			return completionScript(ctx, c.Root(), shellName(c.Args().First()))
		},
	}
}
