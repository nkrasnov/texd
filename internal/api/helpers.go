package api

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/nkrasnov/texd/internal/slug"
	"github.com/nkrasnov/texd/internal/storage"
)

var (
	errInvalidSlug  = errors.New("slug must contain only lowercase letters, numbers, and hyphens")
	errNameRequired = errors.New("name is required")
)

func pathID(r *http.Request) (int64, error) {
	return strconv.ParseInt(r.PathValue("id"), 10, 64)
}

func pathIDFromString(s string) (int64, error) {
	return strconv.ParseInt(s, 10, 64)
}

// validSlug checks a slug for articles and pages: syntax plus the shared
// top-level namespace reservations.
func validSlug(s string) error {
	if !slug.Valid(s) {
		return errors.New("slug must contain only lowercase letters, numbers, and hyphens")
	}
	if slug.Reserved(s) {
		return errors.New("slug is reserved")
	}
	return nil
}

func writeStoreError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, storage.ErrNotFound):
		writeError(w, http.StatusNotFound, "not found")
	case errors.Is(err, storage.ErrSlugTaken):
		writeError(w, http.StatusConflict, "slug already in use")
	default:
		writeError(w, http.StatusInternalServerError, "internal error")
	}
}

func (h *Handler) getSetting(key, fallback string) string {
	v, err := h.store.GetSetting(key)
	if err != nil {
		return fallback
	}
	return v
}
