package server

import (
	"net/http"
	"strings"
	"testing"

	"github.com/nkrasnov/texd/internal/storage"
)

func TestFeed(t *testing.T) {
	h, store := newTestServer(t)
	if _, err := store.CreateArticle(storage.Article{Slug: "post", Title: "Post", BodyMarkdown: "hello", Status: storage.StatusPublished}, nil); err != nil {
		t.Fatalf("create: %v", err)
	}

	rr := get(t, h, "/feed.xml")
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d", rr.Code)
	}
	if ct := rr.Header().Get("Content-Type"); !strings.Contains(ct, "rss") {
		t.Errorf("content-type = %q, want rss", ct)
	}
	body := rr.Body.String()
	if !strings.Contains(body, "<rss") || !strings.Contains(body, "Post") {
		t.Errorf("feed missing content: %s", body)
	}
}
