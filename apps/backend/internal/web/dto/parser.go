package dto

// Parser is a kind of flyer that can be read.
type Parser struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// ParsersResponse lists the parsers, none if no parser service is configured.
type ParsersResponse struct {
	Parsers []Parser `json:"parsers"`
}

// ParseFlyerRequest is the flyer to read, as base64.
type ParseFlyerRequest struct {
	Image string `json:"image"`
}

// ParsedEvent is one event read off a flyer, in the fields of the add event form. A field the
// parser didn't give is empty.
type ParsedEvent struct {
	Title     string   `json:"title"`
	Link      string   `json:"link"`
	Venue     string   `json:"venue"`
	Region    string   `json:"region"`
	Age       string   `json:"age"`
	Date      string   `json:"date"`
	StartTime string   `json:"startTime"`
	DoorsTime string   `json:"doorsTime"`
	CoverCost string   `json:"coverCost"`
	Tags      []string `json:"tags"`
	// Notes say what to check before adding the event.
	Notes []string `json:"notes"`
}

type ParsedFlyerResponse struct {
	Events   []ParsedEvent `json:"events"`
	Problems []string      `json:"problems"`
}
