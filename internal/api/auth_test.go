package api

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/nkrasnov/texd/internal/auth"
	"github.com/nkrasnov/texd/internal/sqlite"
	"github.com/nkrasnov/texd/internal/storage"
)

func newTestMux(t *testing.T) (*http.ServeMux, storage.Store) {
	t.Helper()
	store, err := sqlite.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("sqlite.Open: %v", err)
	}
	t.Cleanup(func() { store.Close() })

	h := New(Config{Store: store, AssetsDir: filepath.Join(t.TempDir(), "assets")})
	mux := http.NewServeMux()
	h.Register(mux)
	return mux, store
}

func createAdmin(t *testing.T, store storage.Store, password string) {
	t.Helper()
	hash, err := auth.HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	if _, err := store.CreateAdmin("admin", hash); err != nil {
		t.Fatalf("CreateAdmin: %v", err)
	}
}

func doJSON(t *testing.T, mux *http.ServeMux, method, path string, body any, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		rd = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, path, rd)
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	return rr
}

func cookieValue(rr *httptest.ResponseRecorder) string {
	for _, c := range rr.Result().Cookies() {
		if c.Name == sessionCookieName {
			return c.Value
		}
	}
	return ""
}

func csrfValue(t *testing.T, rr *httptest.ResponseRecorder) string {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &m); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	v, _ := m["csrf_token"].(string)
	return v
}

func TestLoginAndMe(t *testing.T) {
	mux, store := newTestMux(t)
	createAdmin(t, store, "supersecret")

	rr := doJSON(t, mux, http.MethodPost, "/api/login", loginRequest{Username: "admin", Password: "supersecret"}, nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("login status = %d, body = %s", rr.Code, rr.Body.String())
	}
	token := cookieValue(rr)
	if token == "" {
		t.Fatal("login did not set a session cookie")
	}
	csrf := csrfValue(t, rr)
	if csrf == "" {
		t.Fatal("login did not return a csrf_token")
	}

	rr = doJSON(t, mux, http.MethodGet, "/api/me", nil, map[string]string{"Cookie": sessionCookieName + "=" + token})
	if rr.Code != http.StatusOK {
		t.Fatalf("me status = %d, body = %s", rr.Code, rr.Body.String())
	}
	if got := csrfValue(t, rr); got != csrf {
		t.Errorf("me csrf_token = %q, want %q", got, csrf)
	}
}

func TestLoginWrongPassword(t *testing.T) {
	mux, store := newTestMux(t)
	createAdmin(t, store, "supersecret")

	rr := doJSON(t, mux, http.MethodPost, "/api/login", loginRequest{Username: "admin", Password: "wrong"}, nil)
	if rr.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", rr.Code)
	}
}

func TestLoginRateLimit(t *testing.T) {
	mux, store := newTestMux(t)
	createAdmin(t, store, "supersecret")

	// 5 failures are allowed (401), the 6th is blocked (429).
	for i := 0; i < 5; i++ {
		rr := doJSON(t, mux, http.MethodPost, "/api/login", loginRequest{Username: "admin", Password: "wrong"}, nil)
		if rr.Code != http.StatusUnauthorized {
			t.Fatalf("attempt %d: status = %d, want 401", i+1, rr.Code)
		}
	}
	rr := doJSON(t, mux, http.MethodPost, "/api/login", loginRequest{Username: "admin", Password: "wrong"}, nil)
	if rr.Code != http.StatusTooManyRequests {
		t.Errorf("status after limit = %d, want 429", rr.Code)
	}
}

func TestMeRequiresAuth(t *testing.T) {
	mux, _ := newTestMux(t)
	rr := doJSON(t, mux, http.MethodGet, "/api/me", nil, nil)
	if rr.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", rr.Code)
	}
}

func TestChangePasswordFlow(t *testing.T) {
	mux, store := newTestMux(t)
	createAdmin(t, store, "oldpassword")

	rr := doJSON(t, mux, http.MethodPost, "/api/login", loginRequest{Username: "admin", Password: "oldpassword"}, nil)
	token, csrf := cookieValue(rr), csrfValue(t, rr)

	headers := map[string]string{
		"Cookie":       sessionCookieName + "=" + token,
		"X-CSRF-Token": csrf,
	}
	rr = doJSON(t, mux, http.MethodPut, "/api/me/password", changePasswordRequest{
		CurrentPassword: "oldpassword", NewPassword: "newpassword1",
	}, headers)
	if rr.Code != http.StatusNoContent {
		t.Fatalf("change password status = %d, body = %s", rr.Code, rr.Body.String())
	}

	// Old password no longer works; new one does.
	if rr := doJSON(t, mux, http.MethodPost, "/api/login", loginRequest{Username: "admin", Password: "oldpassword"}, nil); rr.Code != http.StatusUnauthorized {
		t.Errorf("old password login status = %d, want 401", rr.Code)
	}
	if rr := doJSON(t, mux, http.MethodPost, "/api/login", loginRequest{Username: "admin", Password: "newpassword1"}, nil); rr.Code != http.StatusOK {
		t.Errorf("new password login status = %d, want 200", rr.Code)
	}
}

func TestChangePasswordRequiresCSRF(t *testing.T) {
	mux, store := newTestMux(t)
	createAdmin(t, store, "oldpassword")

	rr := doJSON(t, mux, http.MethodPost, "/api/login", loginRequest{Username: "admin", Password: "oldpassword"}, nil)
	token := cookieValue(rr)

	// Missing X-CSRF-Token header.
	rr = doJSON(t, mux, http.MethodPut, "/api/me/password", changePasswordRequest{
		CurrentPassword: "oldpassword", NewPassword: "newpassword1",
	}, map[string]string{"Cookie": sessionCookieName + "=" + token})
	if rr.Code != http.StatusForbidden {
		t.Errorf("status = %d, want 403", rr.Code)
	}
}

func TestChangePasswordWrongCurrent(t *testing.T) {
	mux, store := newTestMux(t)
	createAdmin(t, store, "oldpassword")

	rr := doJSON(t, mux, http.MethodPost, "/api/login", loginRequest{Username: "admin", Password: "oldpassword"}, nil)
	token, csrf := cookieValue(rr), csrfValue(t, rr)

	rr = doJSON(t, mux, http.MethodPut, "/api/me/password", changePasswordRequest{
		CurrentPassword: "wrong", NewPassword: "newpassword1",
	}, map[string]string{"Cookie": sessionCookieName + "=" + token, "X-CSRF-Token": csrf})
	if rr.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", rr.Code)
	}
}

func TestLogout(t *testing.T) {
	mux, store := newTestMux(t)
	createAdmin(t, store, "supersecret")

	rr := doJSON(t, mux, http.MethodPost, "/api/login", loginRequest{Username: "admin", Password: "supersecret"}, nil)
	token := cookieValue(rr)

	rr = doJSON(t, mux, http.MethodPost, "/api/logout", nil, map[string]string{"Cookie": sessionCookieName + "=" + token})
	if rr.Code != http.StatusNoContent {
		t.Fatalf("logout status = %d", rr.Code)
	}

	rr = doJSON(t, mux, http.MethodGet, "/api/me", nil, map[string]string{"Cookie": sessionCookieName + "=" + token})
	if rr.Code != http.StatusUnauthorized {
		t.Errorf("me after logout status = %d, want 401", rr.Code)
	}
}
