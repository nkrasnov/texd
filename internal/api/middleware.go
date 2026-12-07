package api

import (
	"context"
	"crypto/subtle"
	"net/http"

	"github.com/nkrasnov/texd/internal/storage"
)

type ctxKey int

const (
	ctxSession ctxKey = iota
	ctxAdmin
)

// requireAuth loads the session cookie, resolves the admin, and puts both in
// the request context; otherwise it responds 401.
func (h *Handler) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(sessionCookieName)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		sess, err := h.sessions.Lookup(cookie.Value)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		admin, err := h.store.GetAdminByID(sess.AdminID)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		ctx := context.WithValue(r.Context(), ctxSession, sess)
		ctx = context.WithValue(ctx, ctxAdmin, admin)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// requireCSRF enforces the X-CSRF-Token header on state-changing requests
// against the session's synchronizer token.
func (h *Handler) requireCSRF(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			next.ServeHTTP(w, r)
			return
		}
		sess, _ := r.Context().Value(ctxSession).(*storage.Session)
		token := r.Header.Get("X-CSRF-Token")
		if sess == nil || subtle.ConstantTimeCompare([]byte(token), []byte(sess.CSRFToken)) != 1 {
			writeError(w, http.StatusForbidden, "invalid csrf token")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func sessionFromContext(ctx context.Context) *storage.Session {
	s, _ := ctx.Value(ctxSession).(*storage.Session)
	return s
}

func adminFromContext(ctx context.Context) *storage.Admin {
	a, _ := ctx.Value(ctxAdmin).(*storage.Admin)
	return a
}
