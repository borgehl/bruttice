// Package flyerparser lets the web server have a parser service read a flyer.
package flyerparser

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/borgehl/bruttice/packages/go-pkg/parser"
)

// reading a flyer takes a while, but nginx gives up on the admin's request after 60 seconds
const timeout = 45 * time.Second

// maxResponse is the largest answer read from the service, in bytes.
const maxResponse = 1 << 20

// Client calls a parser service, authenticated with the ingest key.
type Client struct {
	baseURL   string
	ingestKey string
	client    *http.Client
}

func NewClient(baseURL string, ingestKey string) *Client {
	return &Client{
		baseURL:   strings.TrimRight(baseURL, "/"),
		ingestKey: ingestKey,
		client:    &http.Client{Timeout: timeout},
	}
}

// Parsers lists the kinds of flyer the service can read.
func (c *Client) Parsers(ctx context.Context) ([]parser.Info, error) {
	var res parser.ListResponse
	err := c.do(ctx, http.MethodGet, "/parsers", nil, &res)
	return res.Parsers, err
}

// Parse reads the events off a flyer. A *parser.RefusedError says why the service would not.
func (c *Client) Parse(ctx context.Context, id string, image []byte) (parser.Result, error) {
	var res parser.Result
	body, err := json.Marshal(parser.Request{Image: image})
	if err != nil {
		return res, err
	}
	err = c.do(ctx, http.MethodPost, "/parsers/"+url.PathEscape(id), body, &res)
	return res, err
}

func (c *Client) do(ctx context.Context, method, path string, body []byte, into any) error {
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.ingestKey)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	reader := io.LimitReader(resp.Body, maxResponse)

	switch resp.StatusCode {
	case http.StatusOK:
		return json.NewDecoder(reader).Decode(into)
	case http.StatusNotFound, http.StatusUnprocessableEntity:
		var refusal parser.ErrorResponse
		if json.NewDecoder(reader).Decode(&refusal) == nil && refusal.Error != "" {
			return &parser.RefusedError{Message: refusal.Error}
		}
	}
	return fmt.Errorf("parser service returned %s", resp.Status)
}
