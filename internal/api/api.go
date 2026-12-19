// Package api implements the CMS JSON API.
package api

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/nkrasnov/texd/internal/auth"
	"github.com/nkrasnov/texd/internal/mail"
	"github.com/nkrasnov/texd/internal/storage"
)

const sessionCookieName = "texd_session"

// Handler serves the CMS API.
type Handler struct {
	store      storage.Store
	sessions   *auth.SessionManager
	limiter    *auth.LoginLimiter
	secure     bool
	sessionTTL time.Duration
	assetsDir  string
	mailer     *mail.Mailer
	domain     string
}

// Config configures the API Handler.
type Config struct {
	Store storage.Store

	// set the Secure flag on the session cookie (TLS on)
	Secure bool

	// SessionTTL defaults to 30 days when left at zero.
	SessionTTL time.Duration

	// AssetsDir is where uploaded images are stored.
	AssetsDir string

	// Mailer delivers subscription notifications; nil disables email.
	Mailer *mail.Mailer

	// Domain is the canonical base URL, used to build notification links.
	Domain string
}

// New returns an API Handler.
func New(cfg Config) *Handler {
	ttl := cfg.SessionTTL
	if ttl <= 0 {
		ttl = 30 * 24 * time.Hour
	}
	return &Handler{
		store:      cfg.Store,
		sessions:   auth.NewSessionManager(cfg.Store, ttl),
		limiter:    auth.NewLoginLimiter(5, time.Minute),
		secure:     cfg.Secure,
		sessionTTL: ttl,
		assetsDir:  cfg.AssetsDir,
		mailer:     cfg.Mailer,
		domain:     cfg.Domain,
	}
}

// Register wires the /api routes into mux.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/login", h.handleLogin)
	mux.HandleFunc("POST /api/logout", h.handleLogout)
	mux.Handle("GET /api/me", h.requireAuth(http.HandlerFunc(h.handleMe)))
	mux.Handle("PUT /api/me/password", h.requireAuth(h.requireCSRF(http.HandlerFunc(h.handleChangePassword))))

	// Articles
	h.route(mux, "GET /api/articles", h.handleListArticles, false)
	h.route(mux, "POST /api/articles", h.handleCreateArticle, true)
	h.route(mux, "GET /api/articles/{id}", h.handleGetArticle, false)
	h.route(mux, "PUT /api/articles/{id}", h.handleUpdateArticle, true)
	h.route(mux, "DELETE /api/articles/{id}", h.handleDeleteArticle, true)

	// Categories
	h.route(mux, "GET /api/categories", h.handleListCategories, false)
	h.route(mux, "POST /api/categories", h.handleCreateCategory, true)
	h.route(mux, "PUT /api/categories/{id}", h.handleUpdateCategory, true)
	h.route(mux, "DELETE /api/categories/{id}", h.handleDeleteCategory, true)

	// Tags
	h.route(mux, "GET /api/tags", h.handleListTags, false)
	h.route(mux, "POST /api/tags", h.handleCreateTag, true)
	h.route(mux, "PUT /api/tags/{id}", h.handleUpdateTag, true)
	h.route(mux, "DELETE /api/tags/{id}", h.handleDeleteTag, true)

	// Settings
	h.route(mux, "GET /api/settings", h.handleGetSettings, false)
	h.route(mux, "PUT /api/settings", h.handleUpdateSettings, true)

	// Assets
	h.route(mux, "POST /api/assets", h.handleUpload, true)

	// Visits
	h.route(mux, "GET /api/visits", h.handleListVisits, false)

	// Subscribers
	h.route(mux, "GET /api/subscribers", h.handleListSubscribers, false)
}

// route registers handler wrapped with auth (and CSRF for writes).
func (h *Handler) route(mux *http.ServeMux, pattern string, handler http.HandlerFunc, write bool) {
	var next http.Handler = handler
	if write {
		next = h.requireCSRF(next)
	}
	next = h.requireAuth(next)
	mux.Handle(pattern, next)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)

	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func decodeJSON(r *http.Request, dst any) error {
	return json.NewDecoder(r.Body).Decode(dst)
}
