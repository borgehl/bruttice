package api

import (
	"context"
	"encoding/base64"
	"errors"
	"net/http"

	"github.com/borgehl/bruttice/apps/backend/internal/web/dto"
	"github.com/borgehl/bruttice/apps/backend/internal/web/mapper"
	"github.com/borgehl/bruttice/packages/go-pkg/parser"
)

// FlyerParser has the parser service read flyers.
type FlyerParser interface {
	Parsers(ctx context.Context) ([]parser.Info, error)
	Parse(ctx context.Context, id string, image []byte) (parser.Result, error)
}

// handleAdminParsers lists the kinds of flyer that can be read, none without a parser service.
func (h *APIHandler) handleAdminParsers(w http.ResponseWriter, r *http.Request) {
	if h.getAuthenticatedUser(r) == nil {
		h.writeError(w, http.StatusUnauthorized, "Authentication required")
		return
	}
	if h.flyerParser == nil {
		h.writeJSON(w, http.StatusOK, mapper.ParsersResponse(nil))
		return
	}
	parsers, err := h.flyerParser.Parsers(r.Context())
	if err != nil {
		h.logger.Errorf("failed to list the parsers: %v", err)
		h.writeError(w, http.StatusBadGateway, "The parser service could not be reached")
		return
	}
	h.writeJSON(w, http.StatusOK, mapper.ParsersResponse(parsers))
}

// handleAdminParseFlyer reads the events off a flyer. Nothing is saved.
func (h *APIHandler) handleAdminParseFlyer(w http.ResponseWriter, r *http.Request) {
	if h.getAuthenticatedUser(r) == nil {
		h.writeError(w, http.StatusUnauthorized, "Authentication required")
		return
	}
	if h.flyerParser == nil {
		h.writeError(w, http.StatusNotFound, "Not found")
		return
	}
	var req dto.ParseFlyerRequest
	if !h.decodeJSON(w, r, &req) {
		return
	}
	image, err := base64.StdEncoding.DecodeString(req.Image)
	if err != nil || len(image) == 0 {
		h.writeError(w, http.StatusBadRequest, "The flyer could not be read")
		return
	}

	result, err := h.flyerParser.Parse(r.Context(), r.PathValue("id"), image)
	if err != nil {
		var refused *parser.RefusedError
		if errors.As(err, &refused) {
			h.writeError(w, http.StatusUnprocessableEntity, refused.Message)
			return
		}
		h.logger.Errorf("failed to parse a flyer: %v", err)
		h.writeError(w, http.StatusBadGateway, "The parser service could not read the flyer")
		return
	}
	h.writeJSON(w, http.StatusOK, mapper.ParsedFlyerResponse(result))
}
