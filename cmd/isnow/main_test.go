package main

import (
	"io"
	"os"
	"strings"
	"syscall"
	"testing"
	"time"
)

// outputs gives this process two pipes as its standard output and its standard error,
// and returns their other ends.
func outputs(t *testing.T) (stdout, stderr *os.File) {
	t.Helper()
	oldOut, oldErr := os.Stdout, os.Stderr
	t.Cleanup(func() { os.Stdout, os.Stderr = oldOut, oldErr })
	stdout, os.Stdout = pipe(t)
	stderr, os.Stderr = pipe(t)
	return stdout, stderr
}

func pipe(t *testing.T) (r, w *os.File) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = r.Close(), w.Close() })
	// A test that waits for a text that does not come fails, and does not hang.
	if err := r.SetReadDeadline(time.Now().Add(10 * time.Second)); err != nil {
		t.Fatal(err)
	}
	return r, w
}

// starts reads the first bytes of r, and reports an error unless they are want.
func starts(t *testing.T, r io.Reader, want string) {
	t.Helper()
	got := make([]byte, len(want))
	if n, err := io.ReadFull(r, got); err != nil || string(got) != want {
		t.Errorf("got %q, %v, want %q", got[:n], err, want)
	}
}

// neverExits is the exit of a program that ends with success.
func neverExits(t *testing.T) func(int) {
	return func(status int) { t.Errorf("got the exit code %d, want no exit", status) }
}

func TestRun_ExitCodes(t *testing.T) {
	for _, tt := range []struct {
		name, args, stderr string
		status             int
	}{
		{name: "the answer no", args: "1999/1/1", status: 1},
		{name: "a wrong pattern", args: "nope", stderr: "isnow: symbol\n", status: 2},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, stderr := outputs(t)
			status := 0
			run(t.Context(), []string{"isnow", tt.args}, func(s int) { status = s })
			if status != tt.status {
				t.Errorf("got the exit code %d, want %d", status, tt.status)
			}
			starts(t, stderr, tt.stderr)
		})
	}
}

// Given a program that runs until a signal,
// when the signal comes,
// then it ends with success, and a command that it ran wrote to the standard output.
func TestRun_EndsAtASignal(t *testing.T) {
	for _, tt := range []struct {
		name, args     string
		stdout, stderr string
		signal         syscall.Signal
	}{
		{name: "a command each second", args: "run *:*:* -- echo hi", stdout: "hi\n", signal: syscall.SIGINT},
		{
			name: "a server", args: "serve --addr 127.0.0.1:0", stderr: "isnow serving on 127.0.0.1:",
			signal: syscall.SIGTERM,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			stdout, stderr := outputs(t)
			ended := make(chan struct{})
			go func() {
				defer close(ended)
				run(t.Context(), append([]string{"isnow"}, strings.Fields(tt.args)...), neverExits(t))
			}()
			starts(t, stdout, tt.stdout)
			starts(t, stderr, tt.stderr)
			if err := syscall.Kill(os.Getpid(), tt.signal); err != nil {
				t.Fatal(err)
			}
			<-ended
		})
	}
}

func TestMain_Version(t *testing.T) {
	args := os.Args
	t.Cleanup(func() { os.Args = args })
	os.Args = []string{"isnow", "--version"}
	stdout, _ := outputs(t)
	main()
	starts(t, stdout, "isnow version dev\n")
}
