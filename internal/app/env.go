// Package app holds the runtime of the program: its clock, its streams, its
// processes, and the instants and zones that its flags name.
package app

import (
	"context"
	"io"
	"net"
	"time"
)

// Clock returns the current instant.
type Clock func() time.Time

// In returns the clock in a zone.
func (c Clock) In(zone *time.Location) Clock {
	return func() time.Time { return c().In(zone) }
}

// Listener opens a network address, as [net.ListenConfig.Listen] does.
type Listener func(ctx context.Context, network, address string) (net.Listener, error)

// Env is the runtime of a command. Its functions must be safe for use by several
// goroutines at once.
type Env struct {
	Now     Clock
	Sleep   Sleeper
	Spawn   Spawner
	Listen  Listener
	Out     io.Writer
	Err     io.Writer
	Version string
}
