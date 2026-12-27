package server

import (
	"context"
	"net/http"
	"strconv"
	"time"

	isnow "github.com/tsvsheet/go-isnow"

	"github.com/tsvsheet/isnow.go/internal/domain"
)

const (
	// mostOccurrences is the largest number of occurrences in one response.
	mostOccurrences = 1000
	// searchBudget is the longest time that the searches of one request take. It keeps
	// a pattern with a long search from using a processor for longer.
	searchBudget = 5 * time.Second
)

// checkBody is the JSON of the check endpoint.
type checkBody struct {
	Isnow     string `json:"isnow"`
	Canonical string `json:"canonical"`
	At        string `json:"at"`
	IsHolding bool   `json:"holds"`
}

// occurrencesBody is the JSON of the next and prev endpoints.
type occurrencesBody struct {
	Isnow       string   `json:"isnow"`
	Canonical   string   `json:"canonical"`
	Occurrences []string `json:"occurrences"`
}

// describeBody is the JSON of the canon, explain, and build endpoints.
type describeBody struct {
	Isnow       string `json:"isnow"`
	Canonical   string `json:"canonical"`
	Explanation string `json:"explanation,omitempty"`
}

// healthBody is the JSON of the health endpoint.
type healthBody struct {
	Status string `json:"status"`
	Now    string `json:"now"`
}

// parameter is the name of a query parameter.
type parameter = string

// is answers 204 if the pattern holds and 412 if it does not.
func (s Server) is(w http.ResponseWriter, r *http.Request, src source) {
	at, ok := s.instant(w, r, "at")
	if !ok {
		return
	}
	if !src.pattern.Holds(at) {
		w.WriteHeader(http.StatusPreconditionFailed)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// check answers whether the pattern holds.
func (s Server) check(w http.ResponseWriter, r *http.Request, src source) {
	at, ok := s.instant(w, r, "at")
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, checkBody{
		Isnow: src.text, Canonical: src.pattern.Canonical(),
		At: at.Format(time.RFC3339), IsHolding: src.pattern.Holds(at),
	})
}

// occurrences returns the handler that answers with the occurrences of a search.
func (s Server) occurrences(search domain.Search) func(http.ResponseWriter, *http.Request, source) {
	return func(w http.ResponseWriter, r *http.Request, src source) {
		from, ok := s.instant(w, r, "from")
		if !ok {
			return
		}
		n, ok := count(w, r)
		if !ok {
			return
		}
		walk := domain.Walk{Search: search, Pattern: src.pattern, From: from, Count: n}
		found, err := collect(r.Context(), walk)
		if err != nil {
			writeStopped(w, err)
			return
		}
		writeJSON(w, http.StatusOK, occurrencesBody{
			Isnow: src.text, Canonical: src.pattern.Canonical(), Occurrences: found,
		})
	}
}

// collect returns the occurrences of a walk that the search budget is enough for.
func collect(ctx context.Context, walk domain.Walk) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, searchBudget)
	defer cancel()
	found := []string{}
	for at, err := range walk.Occurrences(ctx) {
		if err != nil {
			return nil, err
		}
		found = append(found, at.Format(time.RFC3339))
	}
	return found, nil
}

// canon answers with the canonical form of the pattern.
func canon(w http.ResponseWriter, _ *http.Request, src source) {
	writeJSON(w, http.StatusOK, describeBody{Isnow: src.text, Canonical: src.pattern.Canonical()})
}

// explain answers with the canonical form of the pattern and its meaning.
func explain(w http.ResponseWriter, _ *http.Request, src source) {
	writeJSON(w, http.StatusOK, describeBody{
		Isnow: src.text, Canonical: src.pattern.Canonical(), Explanation: src.pattern.Explain(),
	})
}

// build answers with the pattern that the query parameters describe.
func build(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	field := func(name parameter) domain.Field { return domain.Field(query.Get(name)) }
	text := domain.Fields{
		Year: field("year"), Month: field("month"), Day: field("day"),
		Weekday: field("weekday"),
		Hour:    field("hour"), Minute: field("minute"), Second: field("second"),
		Since: field("since"), Until: field("until"),
	}.Pattern()
	p, err := isnow.Parse(text)
	if err != nil {
		writePatternError(w, err)
		return
	}
	explain(w, r, source{text: string(text), pattern: p})
}

// health answers that the server runs.
func (s Server) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, healthBody{Status: "ok", Now: s.now().Format(time.RFC3339)})
}

// instant returns the instant of a query parameter, or the current one if the request
// does not have it. It answers 400 if the instant is not valid.
func (s Server) instant(w http.ResponseWriter, r *http.Request, name parameter) (time.Time, bool) {
	text := r.URL.Query().Get(name)
	if text == "" {
		return s.now(), true
	}
	at, err := time.Parse(time.RFC3339, text)
	if err != nil {
		writeInvalid(w, errorMessage(name+" must be an RFC 3339 instant"))
		return time.Time{}, false
	}
	return at, true
}

// count returns the number of occurrences that a request asks for, and 1 if it does
// not say. It answers 400 if the number is not valid.
func count(w http.ResponseWriter, r *http.Request) (uint, bool) {
	text := r.URL.Query().Get("n")
	if text == "" {
		return 1, true
	}
	n, err := strconv.ParseUint(text, 10, 32)
	if err != nil || n < 1 || n > mostOccurrences {
		writeInvalid(w, "n must be 1..1000")
		return 0, false
	}
	return uint(n), true
}
