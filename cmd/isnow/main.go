// Command isnow tests, derives, explains, schedules, and serves isnow
// date/time patterns. See https://tsvsheet.github.io/docs.isnow.go/.
package main

import (
	"context"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"time"

	"github.com/tsvsheet/isnow.go/internal/app"
	"github.com/tsvsheet/isnow.go/internal/command"
)

// version is the version of the program. The release sets it with the linker flag
// -X main.version.
var version = "dev"

func main() { run(context.Background(), os.Args, os.Exit) }

// run connects the program to the process. It calls exit only for an exit code other
// than 0.
func run(ctx context.Context, args []string, exit func(int)) {
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()
	env := app.Env{
		Now:     time.Now,
		Sleep:   app.NewSleeper(time.After),
		Spawn:   app.NewSpawner(exec.CommandContext, os.Stdout, os.Stderr),
		Listen:  new(net.ListenConfig).Listen,
		Out:     os.Stdout,
		Err:     os.Stderr,
		Version: version,
	}
	if code := int(command.Main(ctx, env, args)); code != 0 {
		exit(code)
	}
}
