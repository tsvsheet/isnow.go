package command

import (
	"bytes"
	"context"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
)

// The program serves at the address that it writes, until its context ends.
func TestServe(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	read, write := io.Pipe()
	var out bytes.Buffer
	env := environment(&out, nil)
	env.Err = write
	done := make(chan ExitCode, 1)
	go func() {
		done <- Main(ctx, env, []string{"isnow", "serve", "--addr", "127.0.0.1:0", "--tz", "Asia/Tokyo"})
	}()
	line := make([]byte, 100)
	n, err := read.Read(line)
	if err != nil {
		t.Fatal(err)
	}
	address, ok := strings.CutPrefix(strings.TrimSpace(string(line[:n])), "isnow serving on ")
	if !ok {
		t.Fatalf("message = %q", line[:n])
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+address+"/v1/is/14", http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	if err := response.Body.Close(); err != nil || response.StatusCode != http.StatusNoContent {
		t.Fatalf("is 14 = %d, %v", response.StatusCode, err)
	}
	cancel()
	if code := <-done; code != Holds {
		t.Fatalf("code = %d", code)
	}
}

func TestServe_addressInUse(t *testing.T) {
	listener, err := new(net.ListenConfig).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = listener.Close() }()
	got := call(t, "serve", "--addr", listener.Addr().String())
	if got.code != Failure || !strings.Contains(got.err, "address already in use") ||
		strings.Contains(got.err, "serving") {
		t.Fatalf("got %+v", got)
	}
}
