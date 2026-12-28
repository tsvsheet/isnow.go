package server_test

import (
	"context"
	"net/http"
	"testing"
)

func TestQueries(t *testing.T) {
	for path, want := range map[string]struct {
		body string
		code int
	}{
		"/v1/is/6?at=2026-01-01T06:00:00Z": {"", http.StatusNoContent},
		"/v1/is/6?at=2026-01-01T07:00:00Z": {"", http.StatusPreconditionFailed},
		"/v1/is/5":                         {"", http.StatusNoContent},
		"/v1/check/M,W,F%20noon?at=2026-07-15T12:00:00Z": {
			`{"isnow":"M,W,F noon","canonical":"*/*/* Monday,Wednesday,Friday 12:00:00","at":"2026-07-15T12:00:00Z","holds":true}` + "\n",
			http.StatusOK,
		},
		"/v1/check/6": {`{"isnow":"6","canonical":"*/*/* * 06:00:00","at":"2026-07-14T05:00:00Z","holds":false}` + "\n", http.StatusOK},
		"/v1/next/6?from=2026-07-14T07:00:00Z&n=2": {
			`{"isnow":"6","canonical":"*/*/* * 06:00:00","occurrences":["2026-07-15T06:00:00Z","2026-07-16T06:00:00Z"]}` + "\n",
			http.StatusOK,
		},
		"/v1/prev/6":            {`{"isnow":"6","canonical":"*/*/* * 06:00:00","occurrences":["2026-07-13T06:00:00Z"]}` + "\n", http.StatusOK},
		"/v1/next/12%20%3C2016": {`{"isnow":"12 \u003c2016","canonical":"*/*/* * 12:00:00 \u003c2016/*/* * *:*:*","occurrences":[]}` + "\n", http.StatusOK},
		"/v1/explain/noon":      {`{"isnow":"noon","canonical":"*/*/* * 12:00:00","explanation":"holds at 12:00:00"}` + "\n", http.StatusOK},
		"/v1/build?hour=12":     {`{"isnow":"*/*/* * 12:00:00","canonical":"*/*/* * 12:00:00","explanation":"holds at 12:00:00"}` + "\n", http.StatusOK},
		"/v1/build?hour=25":     {`{"error":{"code":"range","message":"range"}}` + "\n", http.StatusBadRequest},
		"/healthz":              {`{"status":"ok","now":"2026-07-14T05:00:00Z"}` + "\n", http.StatusOK},
	} {
		expect(t, path, want.code, want.body)
	}
}

// Each field of the builder has its own parameter.
func TestBuild_fields(t *testing.T) {
	const query = "year=2026&month=7&day=1-7&weekday=3&hour=1&minute=2&second=3&since=2011&until=2030"
	const isnow = `2026/7/1-7 3 1:2:3 \u003e=2011 \u003c=2030`
	const canonical = `2026/07/01-07 Tuesday 01:02:03 \u003e=2011/*/* * *:*:* \u003c=2030/*/* * *:*:*`
	rec := get(t.Context(), fixedNow, "/v1/build?"+query)
	prefix := `{"isnow":"` + isnow + `","canonical":"` + canonical + `","explanation":"`
	if got := rec.Body.String(); len(got) < len(prefix) || got[:len(prefix)] != prefix {
		t.Fatalf("got %s, want %s…", got, prefix)
	}
}

func TestQueries_invalid(t *testing.T) {
	const instant = " must be an RFC 3339 instant"
	for path, want := range map[string]string{
		"/v1/is/6?at=bad":        "at" + instant,
		"/v1/check/6?at=bad":     "at" + instant,
		"/v1/next/6?from=bad":    "from" + instant,
		"/v1/next/6?n=0":         "n must be 1..1000",
		"/v1/next/6?n=1001":      "n must be 1..1000",
		"/v1/prev/6?n=many":      "n must be 1..1000",
		"/v1/wait/6?timeout=0s":  "timeout must be more than 0 and at most 10m",
		"/v1/wait/6?timeout=11m": "timeout must be more than 0 and at most 10m",
		"/v1/wait/6?timeout=x":   "timeout must be more than 0 and at most 10m",
	} {
		expect(t, path, http.StatusBadRequest, `{"error":{"code":"parameter","message":"`+want+`"}}`+"\n")
	}
}

// The number of occurrences can be each end of its range.
func TestQueries_most(t *testing.T) {
	for _, n := range []string{"1", "1000"} {
		if rec := get(t.Context(), fixedNow, "/v1/next/*?n="+n); rec.Code != http.StatusOK {
			t.Errorf("n=%s is %d", n, rec.Code)
		}
	}
}

// A client reads a body by the type that its header names.
func TestQueries_contentType(t *testing.T) {
	for _, path := range []string{"/v1/canon/6", "/v1/canon/25", "/healthz"} {
		if got := get(t.Context(), fixedNow, path).Header().Get("Content-Type"); got != "application/json" {
			t.Errorf("%s has Content-Type %q", path, got)
		}
	}
}

// A search ends with the request: 504 if its time is over, 503 if the server stops.
func TestQueries_stopped(t *testing.T) {
	canceled, cancel := context.WithCancel(t.Context())
	cancel()
	expired, cancel := context.WithTimeout(t.Context(), 0)
	defer cancel()
	for _, path := range []string{"/v1/next/6", "/v1/prev/6", "/v1/wait/6"} {
		if rec := get(canceled, fixedNow, path); rec.Code != http.StatusServiceUnavailable {
			t.Errorf("%s of a server that stops = %d", path, rec.Code)
		}
		if rec := get(expired, fixedNow, path); rec.Code != http.StatusGatewayTimeout {
			t.Errorf("%s without time = %d", path, rec.Code)
		}
	}
}
