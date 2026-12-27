package server

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"net/http"

	isnow "github.com/tsvsheet/go-isnow"
)

// indexPage is the interactive page at the root: an evaluator and a builder that use
// the API of this server.
//
//go:embed index.html
var indexPage []byte

// status is an HTTP status code.
type status = int

// errorBody is the JSON of an error.
type errorBody struct {
	Error errorDetail `json:"error"`
}

// errorDetail is the code and the text of an error.
type errorDetail struct {
	Code    errorCode    `json:"code"`
	Message errorMessage `json:"message"`
}

// errorCode names a kind of error.
type errorCode string

// errorMessage is the text of an error for a person.
type errorMessage string

// codeParameter is the code of a query parameter that is not valid.
const codeParameter errorCode = "parameter"

// writeJSON writes a response. A client that is gone does not get it, so the error of
// the write has no reader.
func writeJSON(w http.ResponseWriter, code status, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(body)
}

// writeError writes an error.
func writeError(w http.ResponseWriter, status status, code errorCode, message errorMessage) {
	writeJSON(w, status, errorBody{Error: errorDetail{Code: code, Message: message}})
}

// writeInvalid writes the error of a query parameter.
func writeInvalid(w http.ResponseWriter, message errorMessage) {
	writeError(w, http.StatusBadRequest, codeParameter, message)
}

// writeStopped writes the error of a search or a sleep that its context ended: 504 if
// the time is over, 503 if the server stops. A client that is gone gets neither.
func writeStopped(w http.ResponseWriter, err error) {
	if errors.Is(err, context.DeadlineExceeded) {
		writeError(w, http.StatusGatewayTimeout, "timeout", "derivation exceeded the time budget")
		return
	}
	writeError(w, http.StatusServiceUnavailable, "unavailable", "the server stops")
}

// source is a pattern as the client wrote it, with its parsed form.
type source struct {
	text    string
	pattern isnow.Pattern
}

// withPattern returns a handler that parses the pattern of a request first. It answers
// 400 if the pattern is not valid.
func withPattern(next func(http.ResponseWriter, *http.Request, source)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		text := r.URL.Query().Get("q")
		p, err := isnow.Parse(isnow.PatternText(text))
		if err != nil {
			writePatternError(w, err)
			return
		}
		next(w, r, source{text: text, pattern: p})
	}
}

// writePatternError writes the error of a pattern.
func writePatternError(w http.ResponseWriter, err error) {
	writeError(w, http.StatusBadRequest, errorCode(isnow.Code(err)), errorMessage(err.Error()))
}

// index answers with the interactive page.
func index(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(indexPage)
}

// notFound answers a request for an unknown endpoint.
func notFound(w http.ResponseWriter, _ *http.Request) {
	writeError(w, http.StatusNotFound, "not_found", "no such endpoint")
}
