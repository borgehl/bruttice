// Command parser is a minimal example of a bruttice parser service.
//
// It reads nothing: whatever picture it is sent, it answers one event titled "Base Parser". Replace
// parse() with real reading, and keep the rest. See docs/writing-parsers.md.
//
//	INGEST_KEY=... go run ./examples/parser
package main

import (
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/borgehl/bruttice/packages/go-pkg/ingest"
	"github.com/borgehl/bruttice/packages/go-pkg/parser"
)

const (
	parserID   = "base"
	parserName = "Base Parser"
)

// maxRequest is the largest request read, in bytes. The server sends less.
const maxRequest = 1 << 20

func main() {
	key := os.Getenv("INGEST_KEY")
	if key == "" {
		fmt.Fprintln(os.Stderr, "INGEST_KEY is required")
		os.Exit(1)
	}
	addr := os.Getenv("PARSER_ADDR")
	if addr == "" {
		addr = ":8081"
	}

	server := &http.Server{Addr: addr, Handler: handler(key), ReadHeaderTimeout: 10 * time.Second}
	fmt.Println("parser service listening on", addr)
	if err := server.ListenAndServe(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// handler serves the parser API to callers that have the ingest key.
func handler(key string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /parsers", func(w http.ResponseWriter, _ *http.Request) {
		write(w, http.StatusOK, parser.ListResponse{Parsers: []parser.Info{{ID: parserID, Name: parserName}}})
	})
	mux.HandleFunc("POST /parsers/{id}", func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("id") != parserID {
			write(w, http.StatusNotFound, parser.ErrorResponse{Error: "There is no such parser"})
			return
		}
		var req parser.Request
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxRequest)).Decode(&req); err != nil || len(req.Image) == 0 {
			write(w, http.StatusUnprocessableEntity, parser.ErrorResponse{Error: "No picture was received"})
			return
		}
		write(w, http.StatusOK, parse(req.Image))
	})

	want := []byte("Bearer " + key)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), want) != 1 {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		mux.ServeHTTP(w, r)
	})
}

// parse stands in for reading the flyer.
func parse(_ []byte) parser.Result {
	return parser.Result{Events: []parser.Event{{Event: ingest.Event{Title: parserName}}}}
}

func write(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		fmt.Fprintln(os.Stderr, "write response:", err)
	}
}
