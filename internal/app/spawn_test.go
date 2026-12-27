package app_test

import (
	"bytes"
	"context"
	"os/exec"
	"testing"

	"github.com/tsvsheet/isnow.go/internal/app"
)

func TestNewSpawner(t *testing.T) {
	var out, errOut bytes.Buffer
	spawn := app.NewSpawner(exec.CommandContext, &out, &errOut)
	if err := spawn(t.Context(), "sh", []string{"-c", `echo "$1"; echo "$2" >&2`, "sh", "a b", "c"}); err != nil {
		t.Fatal(err)
	}
	if out.String() != "a b\n" || errOut.String() != "c\n" {
		t.Fatalf("out = %q, err = %q", out.String(), errOut.String())
	}
}

func TestNewSpawner_failure(t *testing.T) {
	spawn := app.NewSpawner(exec.CommandContext, nil, nil)
	if err := spawn(t.Context(), "false", nil); err == nil {
		t.Fatal("a program that fails has no error")
	}
	if err := spawn(t.Context(), "/no/such/program", nil); err == nil {
		t.Fatal("a program that does not exist has no error")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := spawn(ctx, "sleep", []string{"60"}); err == nil {
		t.Fatal("a program of a context that ended has no error")
	}
}
