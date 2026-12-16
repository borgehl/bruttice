package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/borgehl/bruttice/packages/go-pkg/parser"
)

func call(key, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+key)
	w := httptest.NewRecorder()
	handler("secret").ServeHTTP(w, req)
	return w
}

func TestBaseParser(t *testing.T) {
	w := call("secret", http.MethodGet, "/parsers", "")
	var list parser.ListResponse
	if err := json.Unmarshal(w.Body.Bytes(), &list); err != nil || len(list.Parsers) != 1 || list.Parsers[0].ID != "base" {
		t.Errorf("list = %d %s", w.Code, w.Body)
	}

	w = call("secret", http.MethodPost, "/parsers/base", `{"image":"cGljdHVyZQ=="}`)
	var result parser.Result
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil || len(result.Events) != 1 || result.Events[0].Title != "Base Parser" {
		t.Errorf("parse = %d %s", w.Code, w.Body)
	}

	if w := call("wrong", http.MethodGet, "/parsers", ""); w.Code != http.StatusUnauthorized {
		t.Errorf("wrong key = %d", w.Code)
	}
	if w := call("secret", http.MethodPost, "/parsers/other", `{"image":"cGljdHVyZQ=="}`); w.Code != http.StatusNotFound {
		t.Errorf("unknown parser = %d", w.Code)
	}
	if w := call("secret", http.MethodPost, "/parsers/base", `{}`); w.Code != http.StatusUnprocessableEntity {
		t.Errorf("no picture = %d", w.Code)
	}
}
