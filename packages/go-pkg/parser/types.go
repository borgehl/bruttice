// Package parser is the contract between the server and a parser service, which reads the events
// off a flyer. A parser saves nothing: an admin checks each event and adds it. See
// docs/writing-parsers.md.
package parser

import "github.com/borgehl/bruttice/packages/go-pkg/ingest"

// Info is one kind of flyer the service can read.
type Info struct {
	// ID names the parser in its address, lowercase letters, digits and "-".
	ID string `json:"id"`
	// Name is what an admin picks.
	Name string `json:"name"`
}

// ListResponse answers GET <parser-url>/parsers.
type ListResponse struct {
	Parsers []Info `json:"parsers"`
}

// Request is the body of POST <parser-url>/parsers/{id}. The image is base64 in JSON.
type Request struct {
	Image []byte `json:"image"`
}

// Event is one event read off a flyer, with what a person should check.
type Event struct {
	ingest.Event
	Notes []string `json:"notes,omitempty"`
}

// Result is what was read off one flyer.
type Result struct {
	Events []Event `json:"events"`
	// Problems are things that were read but could not be turned into events.
	Problems []string `json:"problems,omitempty"`
}

// ErrorResponse is the body of a refusal, such as for a picture that is not the parser's kind of
// flyer.
type ErrorResponse struct {
	Error string `json:"error"`
}

// RefusedError is a refusal by the service. Its message is meant for the admin.
type RefusedError struct {
	Message string
}

func (e *RefusedError) Error() string { return e.Message }
