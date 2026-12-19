package server

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nkrasnov/texd/internal/api"
	"github.com/nkrasnov/texd/internal/render"
	"github.com/nkrasnov/texd/internal/sqlite"
	"github.com/nkrasnov/texd/internal/storage"
)

func newTestServer(t *testing.T) (http.Handler, storage.Store) {
	t.Helper()
	store, err := sqlite.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("sqlite.Open: %v", err)
	}
	t.Cleanup(func() { store.Close() })

	renderer, err := render.New()
	if err != nil {
		t.Fatalf("render.New: %v", err)
	}

	apiHandler := api.New(api.Config{Store: store})
	return New(Config{Store: store, Renderer: renderer, API: apiHandler, Version: "test"}).Handler(), store
}

func get(t *testing.T, h http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	h.ServeHTTP(rr, req)
	return rr
}

func TestHomeListsPublishedOnly(t *testing.T) {
	h, store := newTestServer(t)
	if _, err := store.CreateArticle(storage.Article{Slug: "pub", Title: "Published", Status: storage.StatusPublished}, nil); err != nil {
		t.Fatalf("create published: %v", err)
	}
	if _, err := store.CreateArticle(storage.Article{Slug: "draft", Title: "Draft", Status: storage.StatusDraft}, nil); err != nil {
		t.Fatalf("create draft: %v", err)
	}

	rr := get(t, h, "/")
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d", rr.Code)
	}
	if !strings.Contains(rr.Body.String(), "Published") {
		t.Error("home should list the published article")
	}
	if strings.Contains(rr.Body.String(), "Draft") {
		t.Error("home should not list the draft article")
	}
}

func TestArticleBySlugRendersMarkdown(t *testing.T) {
	h, store := newTestServer(t)
	if _, err := store.CreateArticle(storage.Article{
		Slug: "hello", Title: "Hello World", BodyMarkdown: "# Heading\n\n```go\nfmt.Println(1)\n```", Status: storage.StatusPublished,
	}, nil); err != nil {
		t.Fatalf("create: %v", err)
	}

	rr := get(t, h, "/hello")
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d", rr.Code)
	}
	body := rr.Body.String()
	if !strings.Contains(body, "Hello World") {
		t.Error("article title missing")
	}
	if !strings.Contains(body, "chroma") {
		t.Error("code highlighting missing")
	}
}

func TestDraftArticleReturns404(t *testing.T) {
	h, store := newTestServer(t)
	if _, err := store.CreateArticle(storage.Article{Slug: "draft", Title: "Draft", Status: storage.StatusDraft}, nil); err != nil {
		t.Fatalf("create: %v", err)
	}
	if rr := get(t, h, "/draft"); rr.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rr.Code)
	}
}

func TestAboutAndCategories(t *testing.T) {
	h, store := newTestServer(t)
	if _, err := store.CreateCategory(storage.Category{Slug: "go", Name: "Go"}); err != nil {
		t.Fatalf("create category: %v", err)
	}
	if err := store.SetSetting("about_markdown", "Hello, I write code."); err != nil {
		t.Fatalf("set about: %v", err)
	}

	if rr := get(t, h, "/about"); rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), "I write code") {
		t.Errorf("/about failed: %d", rr.Code)
	}
	if rr := get(t, h, "/categories"); rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), "Go") {
		t.Errorf("/categories failed: %d", rr.Code)
	}
}

func TestCategoryAndTagListing(t *testing.T) {
	h, store := newTestServer(t)
	cat, err := store.CreateCategory(storage.Category{Slug: "go", Name: "Go"})
	if err != nil {
		t.Fatalf("create category: %v", err)
	}
	tag, err := store.CreateTag(storage.Tag{Slug: "tutorial", Name: "Tutorial"})
	if err != nil {
		t.Fatalf("create tag: %v", err)
	}
	if _, err := store.CreateArticle(storage.Article{
		Slug: "post", Title: "Post", Status: storage.StatusPublished, CategoryID: &cat.ID,
	}, []int64{tag.ID}); err != nil {
		t.Fatalf("create article: %v", err)
	}

	if rr := get(t, h, "/category/go"); rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), "Post") {
		t.Errorf("category listing failed: status %d", rr.Code)
	}
	if rr := get(t, h, "/tag/tutorial"); rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), "Post") {
		t.Errorf("tag listing failed: status %d", rr.Code)
	}
}

func TestUnknownSlugReturns404(t *testing.T) {
	h, _ := newTestServer(t)
	if rr := get(t, h, "/no-such-page"); rr.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rr.Code)
	}
}

func TestHomeSnippetHighlightsCode(t *testing.T) {
	h, store := newTestServer(t)
	body := "Intro prose.\n\n```go\nfunc main() {\n\tfmt.Println(\"hi\")\n}\n```\n\nAfter prose."
	if _, err := store.CreateArticle(storage.Article{Slug: "code-post", Title: "Code Post", BodyMarkdown: body, Status: storage.StatusPublished}, nil); err != nil {
		t.Fatalf("create: %v", err)
	}

	rr := get(t, h, "/")
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d", rr.Code)
	}
	html := rr.Body.String()
	if !strings.Contains(html, "chroma") {
		t.Error("snippet should preserve syntax highlighting (chroma)")
	}
	if !strings.Contains(html, "func") || !strings.Contains(html, "main") {
		t.Error("snippet should include the code content")
	}
}

func TestHomeShowsPreview(t *testing.T) {
	h, store := newTestServer(t)
	if _, err := store.CreateArticle(storage.Article{
		Slug: "p", Title: "Post", BodyMarkdown: "full body text", PreviewMarkdown: "**custom preview**", Status: storage.StatusPublished,
	}, nil); err != nil {
		t.Fatalf("create: %v", err)
	}

	rr := get(t, h, "/")
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d", rr.Code)
	}
	body := rr.Body.String()
	if !strings.Contains(body, "custom preview") {
		t.Error("home should show the preview content")
	}
	if strings.Contains(body, "full body text") {
		t.Error("home should not show the full body when a preview is set")
	}
}

func TestHealthz(t *testing.T) {
	h, _ := newTestServer(t)
	rr := get(t, h, "/healthz")
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d", rr.Code)
	}
	if !strings.Contains(rr.Body.String(), `"status":"ok"`) || !strings.Contains(rr.Body.String(), `"version":"test"`) {
		t.Errorf("healthz body = %s", rr.Body.String())
	}
}

func TestTrackingRecordsVisits(t *testing.T) {
	h, store := newTestServer(t)

	if rr := get(t, h, "/"); rr.Code != http.StatusOK {
		t.Fatalf("status = %d", rr.Code)
	}

	visits, err := store.ListVisits(storage.VisitFilter{})
	if err != nil {
		t.Fatalf("ListVisits: %v", err)
	}
	if len(visits) != 1 || visits[0].Path != "/" {
		t.Errorf("visits = %+v, want exactly one visit to /", visits)
	}
}

func TestSubscribe(t *testing.T) {
	h, store := newTestServer(t)

	// Disabled by default: the subscribe endpoint 404s.
	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/subscribe", strings.NewReader("email=a@example.com"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusNotFound {
		t.Fatalf("disabled subscribe status = %d, want 404", rr.Code)
	}

	if err := store.SetSetting("subscriptions_enabled", "true"); err != nil {
		t.Fatalf("set setting: %v", err)
	}

	rr = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/subscribe", strings.NewReader("email=a@example.com"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusFound || rr.Header().Get("Location") != "/?subscribed=ok" {
		t.Fatalf("subscribe = %d %q, want 302 to /?subscribed=ok", rr.Code, rr.Header().Get("Location"))
	}

	subs, err := store.ListSubscribers()
	if err != nil || len(subs) != 1 || subs[0].Email != "a@example.com" {
		t.Fatalf("subscribers = %+v, %v", subs, err)
	}
}
