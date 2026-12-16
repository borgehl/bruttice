package api

import (
	"context"
	"encoding/base64"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/borgehl/bruttice/packages/go-pkg/ingest"
	"github.com/borgehl/bruttice/packages/go-pkg/models"
	"github.com/borgehl/bruttice/packages/go-pkg/parser"
	"github.com/borgehl/bruttice/packages/go-pkg/platform/logx"
)

type fakeParser struct {
	id    string
	image []byte
	err   error
}

func (f *fakeParser) Parsers(context.Context) ([]parser.Info, error) {
	return []parser.Info{{ID: "hall", Name: "The Hall"}}, f.err
}

func (f *fakeParser) Parse(_ context.Context, id string, image []byte) (parser.Result, error) {
	f.id, f.image = id, image
	return parser.Result{Events: []parser.Event{{Event: ingest.Event{Title: "Show"}}}}, f.err
}

// service is nil for a site without a parser service
func parserRequest(signedIn bool, service FlyerParser, method, path, body string) *httptest.ResponseRecorder {
	h := &APIHandler{
		logger:      logx.NewLogger(nil, nil),
		flyerParser: service,
		authenticate: func(*http.Request) *models.User {
			if signedIn {
				return &models.User{Email: "admin@example.com"}
			}
			return nil
		},
	}
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
	return w
}

func TestListParsers(t *testing.T) {
	w := parserRequest(true, &fakeParser{}, http.MethodGet, "/api/admin/parsers", "")
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"The Hall"`) {
		t.Errorf("list = %d %s", w.Code, w.Body)
	}
	if w := parserRequest(true, nil, http.MethodGet, "/api/admin/parsers", ""); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"parsers":[]`) {
		t.Errorf("without a service = %d %s", w.Code, w.Body)
	}
	if w := parserRequest(false, &fakeParser{}, http.MethodGet, "/api/admin/parsers", ""); w.Code != http.StatusUnauthorized {
		t.Errorf("signed out = %d", w.Code)
	}
	if w := parserRequest(true, &fakeParser{err: errors.New("down")}, http.MethodGet, "/api/admin/parsers", ""); w.Code != http.StatusBadGateway {
		t.Errorf("service down = %d", w.Code)
	}
}

func TestParseFlyer(t *testing.T) {
	const path = "/api/admin/parsers/hall"
	body := `{"image":"` + base64.StdEncoding.EncodeToString(testPNG) + `"}`

	fake := &fakeParser{}
	w := parserRequest(true, fake, http.MethodPost, path, body)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"title":"Show"`) {
		t.Errorf("parse = %d %s", w.Code, w.Body)
	}
	if fake.id != "hall" || string(fake.image) != string(testPNG) {
		t.Errorf("sent %q %q", fake.id, fake.image)
	}

	fake = &fakeParser{}
	if w := parserRequest(false, fake, http.MethodPost, path, body); w.Code != http.StatusUnauthorized || fake.image != nil {
		t.Errorf("signed out = %d", w.Code)
	}
	if w := parserRequest(true, nil, http.MethodPost, path, body); w.Code != http.StatusNotFound {
		t.Errorf("without a service = %d", w.Code)
	}
	if w := parserRequest(true, &fakeParser{}, http.MethodPost, path, `{}`); w.Code != http.StatusBadRequest {
		t.Errorf("no image = %d", w.Code)
	}
	refused := &fakeParser{err: &parser.RefusedError{Message: "no events found"}}
	if w := parserRequest(true, refused, http.MethodPost, path, body); w.Code != http.StatusUnprocessableEntity || !strings.Contains(w.Body.String(), "no events found") {
		t.Errorf("refused = %d %s", w.Code, w.Body)
	}
	if w := parserRequest(true, &fakeParser{err: errors.New("down")}, http.MethodPost, path, body); w.Code != http.StatusBadGateway {
		t.Errorf("service down = %d", w.Code)
	}
}
