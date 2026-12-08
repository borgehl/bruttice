package api

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/borgehl/bruttice/apps/backend/internal/web/dto"
	"github.com/borgehl/bruttice/packages/go-pkg/models"
	"github.com/borgehl/bruttice/packages/go-pkg/platform/dbx"
	"github.com/borgehl/bruttice/packages/go-pkg/platform/logx"
)

type fakeFlyers struct {
	saved []byte
	err   error
}

func (f *fakeFlyers) SaveFlyer(image []byte) (string, error) {
	f.saved = image
	return strings.Repeat("a", 64), f.err
}

func (f *fakeFlyers) FlyerImage(hash string) ([]byte, string, error) {
	if hash != strings.Repeat("a", 64) {
		return nil, "", &dbx.ConfigError{Kind: dbx.ConfigNotFound, Message: "That flyer does not exist"}
	}
	return testPNG, "image/png", nil
}

func flyerRequest(signedIn bool, fake *fakeFlyers, method, path, body string) *httptest.ResponseRecorder {
	h := &APIHandler{
		logger: logx.NewLogger(nil, nil),
		flyers: fake,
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

func TestFlyerUpload(t *testing.T) {
	body := `{"image":"` + base64.StdEncoding.EncodeToString(testPNG) + `"}`

	fake := &fakeFlyers{}
	w := flyerRequest(true, fake, http.MethodPost, "/api/admin/flyers", body)
	var got dto.FlyerUploadResponse
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if w.Code != http.StatusOK || got.URL != "/api/flyers/"+strings.Repeat("a", 64) {
		t.Errorf("upload = %d %s", w.Code, w.Body)
	}
	if string(fake.saved) != string(testPNG) {
		t.Errorf("saved %q", fake.saved)
	}

	fake = &fakeFlyers{}
	if w := flyerRequest(false, fake, http.MethodPost, "/api/admin/flyers", body); w.Code != http.StatusUnauthorized || fake.saved != nil {
		t.Errorf("signed out = %d, saved %q", w.Code, fake.saved)
	}
	for _, bad := range []string{`{}`, `{"image":"not base64!"}`} {
		if w := flyerRequest(true, &fakeFlyers{}, http.MethodPost, "/api/admin/flyers", bad); w.Code != http.StatusBadRequest {
			t.Errorf("%s = %d", bad, w.Code)
		}
	}
	refused := &fakeFlyers{err: &dbx.ConfigError{Kind: dbx.ConfigInvalid, Message: "The flyer is too big"}}
	if w := flyerRequest(true, refused, http.MethodPost, "/api/admin/flyers", body); w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "too big") {
		t.Errorf("refused = %d %s", w.Code, w.Body)
	}
}

// the flyer is on public events, so it is served without a session
func TestFlyerImage(t *testing.T) {
	w := flyerRequest(false, &fakeFlyers{}, http.MethodGet, "/api/flyers/"+strings.Repeat("a", 64), "")
	if w.Code != http.StatusOK || w.Header().Get("Content-Type") != "image/png" || w.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("image = %d %v", w.Code, w.Header())
	}
	if w := flyerRequest(false, &fakeFlyers{}, http.MethodGet, "/api/flyers/nope", ""); w.Code != http.StatusNotFound {
		t.Errorf("unknown = %d", w.Code)
	}
}
