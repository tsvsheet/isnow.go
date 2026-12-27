package app

import (
	"context"
	"io"
	"os/exec"
)

// Program is the name of a program, or the path of one.
type Program string

// Spawner runs a program and waits for its end.
type Spawner func(ctx context.Context, program Program, args []string) error

// Starter prepares a process, as [exec.CommandContext] does.
type Starter func(ctx context.Context, name string, args ...string) *exec.Cmd

// NewSpawner returns a spawner that starts a process with the given output streams.
func NewSpawner(start Starter, stdout, stderr io.Writer) Spawner {
	return func(ctx context.Context, program Program, args []string) error {
		cmd := start(ctx, string(program), args...)
		cmd.Stdout = stdout
		cmd.Stderr = stderr
		return cmd.Run()
	}
}
