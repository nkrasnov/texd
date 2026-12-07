package api

import (
	"crypto/rand"
	"encoding/hex"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

const maxUploadSize = 10 << 20 // 10 MiB

var allowedImageTypes = map[string]string{
	"image/png":  ".png",
	"image/jpeg": ".jpg",
	"image/webp": ".webp",
	"image/gif":  ".gif",
}

func (h *Handler) handleUpload(w http.ResponseWriter, r *http.Request) {
	if h.assetsDir == "" {
		writeError(w, http.StatusInternalServerError, "assets directory not configured")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxUploadSize)
	if err := r.ParseMultipartForm(maxUploadSize); err != nil {
		writeError(w, http.StatusBadRequest, "invalid upload")
		return
	}
	file, _, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "missing file field")
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "read failed")
		return
	}

	ext, ok := allowedImageTypes[http.DetectContentType(data)]
	if !ok {
		writeError(w, http.StatusBadRequest, "unsupported file type: only png, jpg, webp, gif are allowed")
		return
	}

	if err := os.MkdirAll(h.assetsDir, 0o755); err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	name, err := randomHex(16)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	name += ext

	if err := os.WriteFile(filepath.Join(h.assetsDir, name), data, 0o644); err != nil {
		writeError(w, http.StatusInternalServerError, "write failed")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"url": "/assets/" + name})
}

func randomHex(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
