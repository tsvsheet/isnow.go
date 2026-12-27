package server_test

import (
	"net/http"
	"strings"
	"testing"
)

func TestIndex(t *testing.T) {
	rec := get(t.Context(), fixedNow, "/")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "and understand date/time") {
		t.Fatalf("index = %d (%d bytes)", rec.Code, rec.Body.Len())
	}
	if got := rec.Header().Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Fatalf("Content-Type = %q", got)
	}
}

// Each endpoint that takes a pattern answers 400 to a pattern that is not valid.
func TestWithPattern_invalid(t *testing.T) {
	for _, endpoint := range []string{"is", "check", "next", "prev", "canon", "explain", "wait", "watch"} {
		expect(t, "/v1/"+endpoint+"/25", http.StatusBadRequest, `{"error":{"code":"range","message":"range"}}`+"\n")
		expect(t, "/v1/"+endpoint+"/", http.StatusBadRequest, `{"error":{"code":"syntax","message":"syntax"}}`+"\n")
	}
}
