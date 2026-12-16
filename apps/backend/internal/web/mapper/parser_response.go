package mapper

import (
	"github.com/borgehl/bruttice/apps/backend/internal/web/dto"
	"github.com/borgehl/bruttice/packages/go-pkg/parser"
	"github.com/borgehl/bruttice/packages/go-pkg/platform/util"
)

func ParsersResponse(parsers []parser.Info) dto.ParsersResponse {
	ret := dto.ParsersResponse{Parsers: make([]dto.Parser, 0, len(parsers))}
	for _, p := range parsers {
		ret.Parsers = append(ret.Parsers, dto.Parser{ID: p.ID, Name: p.Name})
	}
	return ret
}

// ParsedFlyerResponse gives each event's times as the date and time of the site's time zone,
// which is how the add event form reads them.
func ParsedFlyerResponse(result parser.Result) dto.ParsedFlyerResponse {
	ret := dto.ParsedFlyerResponse{
		Events:   make([]dto.ParsedEvent, 0, len(result.Events)),
		Problems: append([]string{}, result.Problems...),
	}
	for _, e := range result.Events {
		event := dto.ParsedEvent{
			Title:     e.Title,
			Link:      e.Link,
			Venue:     e.Venue,
			Region:    e.Region,
			Age:       e.Age,
			CoverCost: e.CoverCost,
			Tags:      append([]string{}, e.Tags...),
			Notes:     append([]string{}, e.Notes...),
		}
		if !e.StartAt.IsZero() {
			start := e.StartAt.In(util.TZLocation)
			event.Date = start.Format("2006-01-02")
			event.StartTime = start.Format("15:04")
		}
		if e.DoorsAt != nil && !e.DoorsAt.IsZero() {
			event.DoorsTime = e.DoorsAt.In(util.TZLocation).Format("15:04")
		}
		ret.Events = append(ret.Events, event)
	}
	return ret
}
