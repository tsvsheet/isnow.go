package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	isnow "github.com/tsvsheet/go-isnow"

	"github.com/tsvsheet/isnow.go/internal/constants"
)

const (
	// defaultWait is the timeout of a wait that does not set one.
	defaultWait = time.Minute
	// longestWait is the longest timeout of a wait.
	longestWait = 10 * time.Minute
)

// wait answers 204 at the next occurrence. It answers 504 if the timeout ends first,
// and at once if there is no other occurrence.
func (s Server) wait(w http.ResponseWriter, r *http.Request, src source) {
	limit, ok := timeout(w, r)
	if !ok {
		return
	}
	start := s.now()
	next, err := s.next(r.Context(), src.pattern, start)
	if errors.Is(err, constants.ErrNoOccurrence) {
		w.WriteHeader(http.StatusGatewayTimeout)
		return
	}
	if err != nil {
		writeStopped(w, err)
		return
	}
	code, end := http.StatusNoContent, next
	if last := start.Add(limit); next.After(last) {
		code, end = http.StatusGatewayTimeout, last
	}
	if err := s.sleep.Until(r.Context(), s.now, end); err != nil {
		writeStopped(w, err)
		return
	}
	w.WriteHeader(code)
}

// next returns the next occurrence that the search budget is enough for. If there is
// none, the error is [constants.ErrNoOccurrence].
func (s Server) next(ctx context.Context, p isnow.Pattern, from time.Time) (time.Time, error) {
	ctx, cancel := context.WithTimeout(ctx, searchBudget)
	defer cancel()
	next, ok, err := p.NextContext(ctx, from)
	if err == nil && !ok {
		err = constants.ErrNoOccurrence
	}
	return next, err
}

// watch sends an event at each occurrence. It sends the header of the stream at once,
// so a client knows that the stream is open.
func (s Server) watch(w http.ResponseWriter, r *http.Request, src source) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "stream", "streaming unsupported")
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.WriteHeader(http.StatusOK)
	flusher.Flush()
	for {
		next, err := s.next(r.Context(), src.pattern, s.now())
		if err != nil || s.sleep.Until(r.Context(), s.now, next) != nil {
			return
		}
		_, _ = fmt.Fprintf(w, "event: occurrence\ndata: %s\n\n", next.Format(time.RFC3339))
		flusher.Flush()
	}
}

// timeout returns the timeout of a wait. It answers 400 if the timeout is not valid.
func timeout(w http.ResponseWriter, r *http.Request) (time.Duration, bool) {
	text := r.URL.Query().Get("timeout")
	if text == "" {
		return defaultWait, true
	}
	d, err := time.ParseDuration(text)
	if err != nil || d <= 0 || d > longestWait {
		writeInvalid(w, "timeout must be more than 0 and at most 10m")
		return 0, false
	}
	return d, true
}
