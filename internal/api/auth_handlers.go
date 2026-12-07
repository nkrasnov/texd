package api

import (
	"net"
	"net/http"
	"time"

	"github.com/nkrasnov/texd/internal/auth"
)

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type changePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

func (h *Handler) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	ipKey := "ip:" + clientIP(r)
	userKey := "user:" + req.Username
	if h.limiter.TooMany(ipKey) || h.limiter.TooMany(userKey) {
		writeError(w, http.StatusTooManyRequests, "too many login attempts")
		return
	}

	admin, err := h.store.GetAdminByUsername(req.Username)
	if err != nil {
		h.limiter.Record(ipKey)
		h.limiter.Record(userKey)
		writeError(w, http.StatusUnauthorized, "invalid credentials")
		return
	}
	ok, err := auth.VerifyPassword(req.Password, admin.PasswordHash)
	if err != nil || !ok {
		h.limiter.Record(ipKey)
		h.limiter.Record(userKey)
		writeError(w, http.StatusUnauthorized, "invalid credentials")
		return
	}

	h.limiter.Clear(userKey)

	token, csrf, err := h.sessions.Create(admin.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   h.secure,
		SameSite: http.SameSiteLaxMode,
		Expires:  time.Now().Add(h.sessionTTL),
		MaxAge:   int(h.sessionTTL.Seconds()),
	})

	writeJSON(w, http.StatusOK, map[string]any{
		"username":   admin.Username,
		"csrf_token": csrf,
	})
}

func (h *Handler) handleLogout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(sessionCookieName); err == nil {
		_ = h.sessions.Delete(cookie.Value)
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   h.secure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) handleMe(w http.ResponseWriter, r *http.Request) {
	admin := adminFromContext(r.Context())
	sess := sessionFromContext(r.Context())
	writeJSON(w, http.StatusOK, map[string]any{
		"username":   admin.Username,
		"csrf_token": sess.CSRFToken,
	})
}

func (h *Handler) handleChangePassword(w http.ResponseWriter, r *http.Request) {
	admin := adminFromContext(r.Context())

	var req changePasswordRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	ok, err := auth.VerifyPassword(req.CurrentPassword, admin.PasswordHash)
	if err != nil || !ok {
		writeError(w, http.StatusUnauthorized, "invalid current password")
		return
	}
	if len(req.NewPassword) < 8 {
		writeError(w, http.StatusBadRequest, "new password must be at least 8 characters")
		return
	}

	hash, err := auth.HashPassword(req.NewPassword)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if err := h.store.UpdateAdminPassword(admin.ID, hash); err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// clientIP returns the remote address without its port, for rate limiting.
// Behind a reverse proxy this is the proxy's address unless X-Forwarded-For is
// handled; the per-username limit still protects the account in that case.
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
