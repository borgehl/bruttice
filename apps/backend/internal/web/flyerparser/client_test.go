package flyerparser

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/borgehl/bruttice/packages/go-pkg/parser"
)

// a stand-in for a parser service
func standIn(t *testing.T) *Client {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /parsers", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer key" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_, _ = w.Write([]byte(`{"parsers":[{"id":"hall","name":"The Hall"}]}`))
	})
	mux.HandleFunc("POST /parsers/{id}", func(w http.ResponseWriter, r *http.Request) {
		var req parser.Request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || string(req.Image) != "picture" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if r.PathValue("id") != "hall" {
			w.WriteHeader(http.StatusUnprocessableEntity)
			_, _ = w.Write([]byte(`{"error":"no events found"}`))
			return
		}
		_, _ = w.Write([]byte(`{"events":[{"title":"Show","start_at":"2030-01-10T19:00:00Z","age":"21+","notes":["hard to read"]}],"problems":["one line"]}`))
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return NewClient(server.URL+"/", "key")
}

func TestParsers(t *testing.T) {
	got, err := standIn(t).Parsers(context.Background())
	if err != nil || len(got) != 1 || got[0] != (parser.Info{ID: "hall", Name: "The Hall"}) {
		t.Errorf("parsers = %v, %v", got, err)
	}
}

func TestParse(t *testing.T) {
	client := standIn(t)

	res, err := client.Parse(context.Background(), "hall", []byte("picture"))
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Events) != 1 || res.Events[0].Title != "Show" || res.Events[0].Notes[0] != "hard to read" || len(res.Problems) != 1 {
		t.Errorf("result = %+v", res)
	}

	var refused *parser.RefusedError
	if _, err := client.Parse(context.Background(), "other", []byte("picture")); !errors.As(err, &refused) || refused.Message != "no events found" {
		t.Errorf("refusal = %v", err)
	}
	if _, err := client.Parse(context.Background(), "hall", []byte("bad")); err == nil || errors.As(err, &refused) {
		t.Errorf("failure = %v", err)
	}
}
