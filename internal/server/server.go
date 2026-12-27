// Package server implements the HTTP API of isnow: the membership test, occurrences,
// the builder, a long poll, and a stream of events. The API is described at
// https://tsvsheet.github.io/docs.isnow.go/http/.
package server

import (
	"context"
	"errors"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/tsvsheet/isnow.go/internal/app"
	"github.com/tsvsheet/isnow.go/internal/domain"
)

const (
	// readTimeout is the longest time that a client can take to send a request.
	readTimeout = 10 * time.Second
	// shutdownTimeout is the longest time that the server waits for open requests.
	shutdownTimeout = 5 * time.Second
)

// Server is the HTTP API with its clock and its sleeper.
type Server struct {
	now   app.Clock
	sleep app.Sleeper
}

// New returns a server.
func New(now app.Clock, sleep app.Sleeper) Server {
	return Server{now: now, sleep: sleep}
}

// Serve answers the requests of a listener.
//
// Contract:
//   - V1: Serve returns nil when the context ends, after it closes the listener.
//   - V2: the end of the context ends each open request, also a wait and a stream.
//   - V3: if the listener fails, Serve returns its error.
func (s Server) Serve(ctx context.Context, listener net.Listener) error {
	srv := &http.Server{
		Handler:     s.Handler(),
		ReadTimeout: readTimeout,
		BaseContext: func(net.Listener) context.Context { return ctx },
	}
	stopped := make(chan error, 1)
	stop := context.AfterFunc(ctx, func() {
		limit, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
		defer cancel()
		stopped <- srv.Shutdown(limit)
	})
	defer stop()
	if err := srv.Serve(listener); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return <-stopped
}

// Handler returns the handler of the API.
//
// Contract:
//   - H1: a pattern is the rest of the path after the name of the endpoint, or the
//     query parameter q. Each "/" of a pattern counts, also two in a row.
//   - H2: no response can be stored by a cache.
//   - H3: an error is a JSON object with a code and a message.
func (s Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/is/{$}", withPattern(s.is))
	mux.HandleFunc("GET /v1/check/{$}", withPattern(s.check))
	mux.HandleFunc("GET /v1/next/{$}", withPattern(s.occurrences(domain.Next)))
	mux.HandleFunc("GET /v1/prev/{$}", withPattern(s.occurrences(domain.Prev)))
	mux.HandleFunc("GET /v1/canon/{$}", withPattern(canon))
	mux.HandleFunc("GET /v1/explain/{$}", withPattern(explain))
	mux.HandleFunc("GET /v1/wait/{$}", withPattern(s.wait))
	mux.HandleFunc("GET /v1/watch/{$}", withPattern(s.watch))
	mux.HandleFunc("GET /v1/build", build)
	mux.HandleFunc("GET /healthz", s.health)
	mux.HandleFunc("GET /{$}", index)
	mux.HandleFunc("/", notFound)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		mux.ServeHTTP(w, patternInQuery(r))
	})
}

// patternInQuery moves the pattern of a request from its path to the query parameter
// q. The router does not keep "//" in a path, but "2000//" is a pattern.
func patternInQuery(r *http.Request) *http.Request {
	rest, ok := strings.CutPrefix(r.URL.Path, "/v1/")
	endpoint, pattern, _ := strings.Cut(rest, "/")
	if !ok || pattern == "" {
		return r
	}
	query := r.URL.Query()
	query.Set("q", pattern)
	moved := r.Clone(r.Context())
	moved.URL.Path = "/v1/" + endpoint + "/"
	moved.URL.RawPath = ""
	moved.URL.RawQuery = query.Encode()
	return moved
}
