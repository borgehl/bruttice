package mapper

import (
	"strings"
	"testing"
	"time"

	"github.com/borgehl/bruttice/apps/backend/internal/web/dto"
	"github.com/borgehl/bruttice/packages/go-pkg/ingest"
	"github.com/borgehl/bruttice/packages/go-pkg/models"
	"github.com/borgehl/bruttice/packages/go-pkg/platform/configx"
)

func TestFlyerURL(t *testing.T) {
	cases := map[string]string{
		"":                           "",
		"   ":                        "",
		"https://x.example/a.jpg":    "https://x.example/a.jpg",
		" http://x.example/a.jpg ":   "http://x.example/a.jpg",
		"javascript:alert(1)":        "",
		"data:image/png;base64,AAAA": "",
		"x.example/a.jpg":            "",
	}
	for in, want := range cases {
		if got := FlyerURL(in); got != want {
			t.Errorf("FlyerURL(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestAdminFlyerURL(t *testing.T) {
	uploaded := UploadedFlyerPath + strings.Repeat("0f", 32)
	cases := map[string]string{
		uploaded:                         uploaded,
		" " + uploaded + " ":             uploaded,
		"https://x.example/a.jpg":        "https://x.example/a.jpg",
		uploaded + "/../admin/dashboard": "",
		UploadedFlyerPath + "nope":       "",
		"/api/admin/dashboard":           "",
		"//x.example" + uploaded:         "",
	}
	for in, want := range cases {
		if got := AdminFlyerURL(in); got != want {
			t.Errorf("AdminFlyerURL(%q) = %q, want %q", in, got, want)
		}
	}
	// only an admin can use an uploaded flyer
	if got := FlyerURL(uploaded); got != "" {
		t.Errorf("FlyerURL(%q) = %q", uploaded, got)
	}
}

func TestAdminAddEventFlyer(t *testing.T) {
	uploaded := UploadedFlyerPath + strings.Repeat("a", 64)
	req := dto.AdminAddEventRequest{Title: "T", Date: "2030-01-10", StartTime: "19:00", FlyerURL: uploaded}
	event, err := AdminAddEventRequest(req, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if event.FlyerURL != uploaded {
		t.Errorf("flyer = %q", event.FlyerURL)
	}
}

func TestFlyerReachesResponses(t *testing.T) {
	e := event("Show", time.Date(2030, 1, 10, 19, 0, 0, 0, time.UTC))
	if got := EventResponse(e).FlyerURL; got != "" {
		t.Errorf("no flyer: %q", got)
	}
	e.FlyerURL = "https://x.example/a.jpg"
	if got := EventResponse(e).FlyerURL; got != e.FlyerURL {
		t.Errorf("public flyer = %q", got)
	}
	if got := adminEventResponse(e).FlyerURL; got != e.FlyerURL {
		t.Errorf("admin flyer = %q", got)
	}
}

func TestIngestEventFlyer(t *testing.T) {
	now := time.Now()
	in := ingest.Event{Title: "T", StartAt: now, Age: "21+", FlyerURL: "https://x.example/a.jpg"}
	if got := IngestEvent(in, ingest.VenueInfo{Name: "V"}, now).FlyerURL; got != in.FlyerURL {
		t.Errorf("flyer = %q", got)
	}
	in.FlyerURL = "javascript:alert(1)"
	if got := IngestEvent(in, ingest.VenueInfo{Name: "V"}, now).FlyerURL; got != "" {
		t.Errorf("a non-http flyer is dropped: %q", got)
	}
}

func TestVenueResponsesRegion(t *testing.T) {
	got := VenueResponses([]models.Venue{{Name: "A", DefaultRegion: "tulsa"}, {Name: "B"}})
	if got[0].Region != "tulsa" || got[1].Region != "" {
		t.Errorf("regions = %q, %q", got[0].Region, got[1].Region)
	}
}

func TestSiteResponse(t *testing.T) {
	got := SiteResponse(configx.ConfigRawSite{Name: "N", Region: "R", ContactEmail: "a@b.c", Description: "D"})
	if got.Name != "N" || got.Region != "R" || got.ContactForm || got.Description != "D" {
		t.Errorf("site = %+v", got)
	}
}
