package api

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/nkrasnov/texd/internal/storage"
)

func login(t *testing.T, mux *http.ServeMux, password string) (cookie, csrf string) {
	t.Helper()
	rr := doJSON(t, mux, http.MethodPost, "/api/login", loginRequest{Username: "admin", Password: password}, nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("login status = %d, body = %s", rr.Code, rr.Body.String())
	}
	return cookieValue(rr), csrfValue(t, rr)
}

func authHeaders(cookie, csrf string) map[string]string {
	return map[string]string{
		"Cookie":       sessionCookieName + "=" + cookie,
		"X-CSRF-Token": csrf,
	}
}

func articleID(t *testing.T, rr *httptest.ResponseRecorder) int64 {
	t.Helper()
	var a storage.Article
	if err := json.Unmarshal(rr.Body.Bytes(), &a); err != nil {
		t.Fatalf("decode article: %v", err)
	}
	return a.ID
}

func TestArticleCRUDViaAPI(t *testing.T) {
	mux, store := newTestMux(t)
	createAdmin(t, store, "pw")
	cookie, csrf := login(t, mux, "pw")

	rr := doJSON(t, mux, http.MethodPost, "/api/articles", articleRequest{
		Slug: "my-post", Title: "My Post", BodyMarkdown: "# hi", Status: "draft",
	}, authHeaders(cookie, csrf))
	if rr.Code != http.StatusCreated {
		t.Fatalf("create status = %d, body = %s", rr.Code, rr.Body.String())
	}
	id := articleID(t, rr)

	rr = doJSON(t, mux, http.MethodGet, "/api/articles", nil, map[string]string{"Cookie": sessionCookieName + "=" + cookie})
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), "My Post") {
		t.Fatalf("list failed: %d", rr.Code)
	}

	rr = doJSON(t, mux, http.MethodPut, "/api/articles/"+strconv.FormatInt(id, 10), articleRequest{
		Slug: "my-post", Title: "My Post", BodyMarkdown: "# hi", Status: "published",
	}, authHeaders(cookie, csrf))
	if rr.Code != http.StatusOK {
		t.Fatalf("update status = %d, body = %s", rr.Code, rr.Body.String())
	}

	rr = doJSON(t, mux, http.MethodDelete, "/api/articles/"+strconv.FormatInt(id, 10), nil, authHeaders(cookie, csrf))
	if rr.Code != http.StatusNoContent {
		t.Fatalf("delete status = %d", rr.Code)
	}
}

func TestArticleSlugConflict(t *testing.T) {
	mux, store := newTestMux(t)
	createAdmin(t, store, "pw")
	cookie, csrf := login(t, mux, "pw")

	doJSON(t, mux, http.MethodPost, "/api/articles", articleRequest{Slug: "same", Title: "A", Status: "draft"}, authHeaders(cookie, csrf))
	rr := doJSON(t, mux, http.MethodPost, "/api/articles", articleRequest{Slug: "same", Title: "B", Status: "draft"}, authHeaders(cookie, csrf))
	if rr.Code != http.StatusConflict {
		t.Errorf("duplicate slug status = %d, want 409", rr.Code)
	}
}

func TestCategoryTagSettingsViaAPI(t *testing.T) {
	mux, store := newTestMux(t)
	createAdmin(t, store, "pw")
	cookie, csrf := login(t, mux, "pw")

	if rr := doJSON(t, mux, http.MethodPost, "/api/categories", nameSlugRequest{Slug: "go", Name: "Go"}, authHeaders(cookie, csrf)); rr.Code != http.StatusCreated {
		t.Fatalf("create category = %d", rr.Code)
	}
	if rr := doJSON(t, mux, http.MethodPost, "/api/tags", nameSlugRequest{Slug: "tutorial", Name: "Tutorial"}, authHeaders(cookie, csrf)); rr.Code != http.StatusCreated {
		t.Fatalf("create tag = %d", rr.Code)
	}

	title := "My Site"
	if rr := doJSON(t, mux, http.MethodPut, "/api/settings", settingsRequest{SiteTitle: &title}, authHeaders(cookie, csrf)); rr.Code != http.StatusNoContent {
		t.Fatalf("update settings = %d", rr.Code)
	}
	rr := doJSON(t, mux, http.MethodGet, "/api/settings", nil, map[string]string{"Cookie": sessionCookieName + "=" + cookie})
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), "My Site") {
		t.Fatalf("get settings = %d, %s", rr.Code, rr.Body.String())
	}
}

func TestUploadImageAndRejectOther(t *testing.T) {
	mux, store := newTestMux(t)
	createAdmin(t, store, "pw")
	cookie, csrf := login(t, mux, "pw")

	png := []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A}
	rr := uploadFile(t, mux, cookie, csrf, "img.png", png)
	if rr.Code != http.StatusCreated || !strings.Contains(rr.Body.String(), "/assets/") {
		t.Fatalf("upload status = %d, body = %s", rr.Code, rr.Body.String())
	}

	rr = uploadFile(t, mux, cookie, csrf, "x.txt", []byte("hello"))
	if rr.Code != http.StatusBadRequest {
		t.Errorf("non-image upload status = %d, want 400", rr.Code)
	}
}

func uploadFile(t *testing.T, mux *http.ServeMux, cookie, csrf, filename string, content []byte) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	fw, err := w.CreateFormFile("file", filename)
	if err != nil {
		t.Fatalf("CreateFormFile: %v", err)
	}
	if _, err := fw.Write(content); err != nil {
		t.Fatalf("write: %v", err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/assets", &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.Header.Set("Cookie", sessionCookieName+"="+cookie)
	req.Header.Set("X-CSRF-Token", csrf)
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	return rr
}
