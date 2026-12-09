package api

import (
	"encoding/base64"
	"errors"
	"net/http"

	"github.com/borgehl/bruttice/apps/backend/internal/web/dto"
	"github.com/borgehl/bruttice/apps/backend/internal/web/mapper"
	"github.com/borgehl/bruttice/packages/go-pkg/platform/dbx"
)

// flyerStore keeps the flyers admins upload.
type flyerStore interface {
	SaveFlyer(image []byte) (string, error)
	FlyerImage(hash string) ([]byte, string, error)
}

// handleAdminFlyerUpload stores a flyer and says where it is served.
func (h *APIHandler) handleAdminFlyerUpload(w http.ResponseWriter, r *http.Request) {
	if h.getAuthenticatedUser(r) == nil {
		h.writeError(w, http.StatusUnauthorized, "Authentication required")
		return
	}
	var req dto.FlyerUploadRequest
	if !h.decodeJSON(w, r, &req) {
		return
	}
	image, err := base64.StdEncoding.DecodeString(req.Image)
	if err != nil || len(image) == 0 {
		h.writeError(w, http.StatusBadRequest, "The flyer could not be read")
		return
	}

	hash, err := h.flyers.SaveFlyer(image)
	if err != nil {
		var configErr *dbx.ConfigError
		if errors.As(err, &configErr) {
			h.writeError(w, http.StatusBadRequest, configErr.Message)
			return
		}
		h.logger.Errorf("failed to save a flyer: %v", err)
		h.writeError(w, http.StatusInternalServerError, "Failed to save the flyer")
		return
	}
	h.writeJSON(w, http.StatusOK, dto.FlyerUploadResponse{URL: mapper.UploadedFlyerPath + hash})
}

// handleFlyerImage serves an uploaded flyer. Its address is a hash of the image, so it can
// be cached for good.
func (h *APIHandler) handleFlyerImage(w http.ResponseWriter, r *http.Request) {
	image, kind, err := h.flyers.FlyerImage(r.PathValue("hash"))
	if err != nil {
		var configErr *dbx.ConfigError
		if errors.As(err, &configErr) {
			h.writeError(w, http.StatusNotFound, "Not found")
			return
		}
		h.logger.Errorf("failed to load a flyer: %v", err)
		h.writeError(w, http.StatusInternalServerError, "Failed to load the flyer")
		return
	}
	w.Header().Set("Content-Type", kind)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(image)
}
