package server_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/synctest"
	"time"

	"github.com/tsvsheet/isnow.go/internal/app"
	"github.com/tsvsheet/isnow.go/internal/server"
)

// The clock of a synctest bubble starts at midnight on 2000-01-01.
func utc() time.Time { return time.Now().UTC() }

func TestWait(t *testing.T) {
	for path, want := range map[string]struct {
		code  int
		slept time.Duration
	}{
		"/v1/wait/*":             {http.StatusNoContent, time.Minute},
		"/v1/wait/*?timeout=5m":  {http.StatusNoContent, time.Minute},
		"/v1/wait/*?timeout=59s": {http.StatusGatewayTimeout, 59 * time.Second},
		"/v1/wait/6":             {http.StatusGatewayTimeout, time.Minute},
		"/v1/wait/6?timeout=10m": {http.StatusGatewayTimeout, 10 * time.Minute},
		"/v1/wait/12%20%3C1999":  {http.StatusGatewayTimeout, 0},
	} {
		t.Run(path, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				start := time.Now()
				rec := get(t.Context(), utc, path)
				if rec.Code != want.code || time.Since(start) != want.slept {
					t.Fatalf("got %d after %v, want %d after %v", rec.Code, time.Since(start), want.code, want.slept)
				}
			})
		})
	}
}

// A wait that the server ends is not an occurrence.
func TestWait_stopped(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		time.AfterFunc(time.Second, cancel)
		if rec := get(ctx, utc, "/v1/wait/*"); rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("got %d", rec.Code)
		}
	})
}

func TestWatch(t *testing.T) {
	for path, want := range map[string]string{
		"/v1/watch/6": "event: occurrence\ndata: 2000-01-01T06:00:00Z\n\n" +
			"event: occurrence\ndata: 2000-01-02T06:00:00Z\n\n",
		"/v1/watch/2000/1/1%201": "event: occurrence\ndata: 2000-01-01T01:00:00Z\n\n",
		"/v1/watch/12%20%3C1999": "",
	} {
		t.Run(path, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithTimeout(t.Context(), 40*time.Hour)
				defer cancel()
				rec := get(ctx, utc, path)
				if rec.Code != http.StatusOK || rec.Body.String() != want || !rec.Flushed {
					t.Fatalf("got %d %q", rec.Code, rec.Body.String())
				}
			})
		})
	}
}

// plainWriter is a response that cannot send its parts early.
type plainWriter struct{ http.ResponseWriter }

func TestWatch_unsupported(t *testing.T) {
	rec := httptest.NewRecorder()
	r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/watch/6", http.NoBody)
	server.New(fixedNow, app.NewSleeper(time.After)).Handler().ServeHTTP(plainWriter{rec}, r)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("got %d", rec.Code)
	}
}

// countingWriter counts the parts that a response sends early.
type countingWriter struct {
	*httptest.ResponseRecorder
	sent *int
}

func (w countingWriter) Flush() { *w.sent++ }

// Each event leaves at its own time. A client would otherwise get all of them at the end.
func TestWatch_sendsEachEvent(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), 40*time.Hour)
		defer cancel()
		sent := 0
		r := httptest.NewRequestWithContext(ctx, http.MethodGet, "/v1/watch/6", http.NoBody)
		w := countingWriter{ResponseRecorder: httptest.NewRecorder(), sent: &sent}
		server.New(utc, app.NewSleeper(time.After)).Handler().ServeHTTP(w, r)
		if sent != 3 {
			t.Fatalf("sent %d parts, want the header and two events", sent)
		}
	})
}
