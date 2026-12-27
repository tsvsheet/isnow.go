package server_test

import (
	"bufio"
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/tsvsheet/isnow.go/internal/app"
	"github.com/tsvsheet/isnow.go/internal/server"
)

// fixedNow is 05:00 on 2026-07-14, a Tuesday.
func fixedNow() time.Time { return time.Date(2026, 7, 14, 5, 0, 0, 0, time.UTC) }

// get sends a request to a server and returns its response.
func get(ctx context.Context, now app.Clock, path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	handler := server.New(now, app.NewSleeper(time.After)).Handler()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, http.NoBody).WithContext(ctx))
	return rec
}

// expect compares a response with the wanted code and body.
func expect(t *testing.T, path string, code int, body string) {
	t.Helper()
	rec := get(t.Context(), fixedNow, path)
	if rec.Code != code || rec.Body.String() != body {
		t.Errorf("%s = %d %q, want %d %q", path, rec.Code, rec.Body.String(), code, body)
	}
}

// H1: each "/" of a pattern in the path counts.
func TestHandler_patternInPath(t *testing.T) {
	for path, want := range map[string]string{
		"/v1/canon/6":                       `{"isnow":"6","canonical":"*/*/* * 06:00:00"}`,
		"/v1/canon/?q=6":                    `{"isnow":"6","canonical":"*/*/* * 06:00:00"}`,
		"/v1/canon//1%2018":                 `{"isnow":"/1 18","canonical":"*/*/01 * 18:00:00"}`,
		"/v1/canon/2000//%20::0+[5]":        `{"isnow":"2000// ::0+[5]","canonical":"2000/*/* * *:*:0+[5]"}`,
		"/v1/canon/M,W,F.noon":              `{"isnow":"M,W,F.noon","canonical":"*/*/* Monday,Wednesday,Friday 12:00:00"}`,
		"/v1/canon/%2F1%2018":               `{"isnow":"/1 18","canonical":"*/*/01 * 18:00:00"}`,
		"/v1/canon/6?q=7":                   `{"isnow":"6","canonical":"*/*/* * 06:00:00"}`,
		"/v1/canon/12%20%3E=2011%20%3C2016": `{"isnow":"12 \u003e=2011 \u003c2016","canonical":"*/*/* * 12:00:00 \u003e=2011/*/* * *:*:* \u003c2016/*/* * *:*:*"}`,
	} {
		expect(t, path, http.StatusOK, want+"\n")
	}
}

func TestHandler_notFound(t *testing.T) {
	want := `{"error":{"code":"not_found","message":"no such endpoint"}}` + "\n"
	for _, path := range []string{"/no/such/route", "/v1/bogus/6", "/v1/build/6"} {
		expect(t, path, http.StatusNotFound, want)
	}
}

// H2: no response can be stored by a cache.
func TestHandler_noStore(t *testing.T) {
	for _, path := range []string{"/", "/healthz", "/v1/is/6", "/v1/is/25", "/bogus"} {
		if got := get(t.Context(), fixedNow, path).Header().Get("Cache-Control"); got != "no-store" {
			t.Errorf("%s has Cache-Control %q", path, got)
		}
	}
}

// listen opens an address of this computer.
func listen(t *testing.T) net.Listener {
	t.Helper()
	listener, err := new(net.ListenConfig).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	return listener
}

// V1 and V2: the end of the context ends a stream and a wait, and Serve returns nil.
func TestServer_Serve_openRequests(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	listener := listen(t)
	done := make(chan error, 1)
	go func() { done <- server.New(time.Now, app.NewSleeper(time.After)).Serve(ctx, listener) }()

	// The header of the stream arrives before the first event.
	stream := request(t, listener, "/v1/watch/?q=1/1+0")
	defer func() { _ = stream.Body.Close() }()
	if stream.StatusCode != http.StatusOK || stream.Header.Get("Content-Type") != "text/event-stream" {
		t.Fatalf("watch = %d, %v", stream.StatusCode, stream.Header)
	}
	start := time.Now()
	cancel()
	if err := <-done; err != nil {
		t.Fatalf("Serve = %v", err)
	}
	if took := time.Since(start); took > 3*time.Second {
		t.Fatalf("the server took %v to stop", took)
	}
	if _, err := bufio.NewReader(stream.Body).ReadByte(); err == nil {
		t.Fatal("the stream has an event")
	}
}

// request sends a request to a listener and returns the response. The caller closes its body.
func request(t *testing.T, listener net.Listener, path string) *http.Response {
	t.Helper()
	r, err := http.NewRequestWithContext(
		t.Context(),
		http.MethodGet,
		"http://"+listener.Addr().String()+path,
		http.NoBody,
	)
	if err != nil {
		t.Fatal(err)
	}
	response, err := http.DefaultClient.Do(r)
	if err != nil {
		t.Fatal(err)
	}
	return response
}

// V3: a listener that fails ends the server.
func TestServer_Serve_listenerFails(t *testing.T) {
	listener := listen(t)
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	if err := server.New(time.Now, nil).Serve(t.Context(), listener); !errors.Is(err, net.ErrClosed) {
		t.Fatalf("Serve = %v", err)
	}
}
