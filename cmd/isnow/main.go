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

func main() { os.Exit(run()) }

// run connects the program to the process and returns its exit code.
func run() int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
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
	return int(command.Main(ctx, env, os.Args))
}
