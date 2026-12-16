package mapper

import (
	"testing"
	"time"

	"github.com/borgehl/bruttice/packages/go-pkg/ingest"
	"github.com/borgehl/bruttice/packages/go-pkg/parser"
	"github.com/borgehl/bruttice/packages/go-pkg/platform/util"
)

func TestParsedFlyerResponse(t *testing.T) {
	start := time.Date(2030, 1, 10, 19, 30, 0, 0, util.TZLocation)
	doors := start.Add(-time.Hour)
	got := ParsedFlyerResponse(parser.Result{Events: []parser.Event{
		// the service can give times in any zone
		{Event: ingest.Event{Title: "Show", StartAt: start.UTC(), DoorsAt: &doors, Tags: []string{"music"}}, Notes: []string{"check"}},
		{Event: ingest.Event{Title: "No time"}},
	}})

	first := got.Events[0]
	if first.Date != "2030-01-10" || first.StartTime != "19:30" || first.DoorsTime != "18:30" || first.Notes[0] != "check" {
		t.Errorf("event = %+v", first)
	}
	second := got.Events[1]
	if second.Date != "" || second.StartTime != "" || second.DoorsTime != "" {
		t.Errorf("event without a time = %+v", second)
	}
	// the page reads these as lists
	if second.Tags == nil || second.Notes == nil || got.Problems == nil {
		t.Errorf("nil list in %+v", got)
	}
}
