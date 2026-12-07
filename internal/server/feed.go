package server

import (
	"net/http"
	"strings"

	"github.com/nkrasnov/texd/internal/feed"
	"github.com/nkrasnov/texd/internal/storage"
)

func (s *Server) handleFeed(w http.ResponseWriter, r *http.Request) {
	articles, err := s.store.ListArticles(storage.ArticleFilter{Status: publishedStatus()})
	if err != nil {
		s.serverError(w, err)
		return
	}

	base := s.baseURL(r)
	items := make([]feed.Item, 0, len(articles))
	for _, a := range articles {
		body, err := s.renderer.Markdown(a.BodyMarkdown)
		if err != nil {
			s.serverError(w, err)
			return
		}
		pub := a.CreatedAt
		if a.PublishedAt != nil {
			pub = *a.PublishedAt
		}
		items = append(items, feed.Item{
			Title:       a.Title,
			Link:        base + "/" + a.Slug,
			PubDate:     pub,
			Description: body,
		})
	}

	out, err := feed.Build(s.setting("site_title", "texd"), s.setting("site_description", ""), base, items)
	if err != nil {
		s.serverError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/rss+xml; charset=utf-8")
	_, _ = w.Write(out)
}

// baseURL returns the canonical base URL for absolute links, falling back to
// the request's scheme and Host when no --domain is configured.
func (s *Server) baseURL(r *http.Request) string {
	if s.domain != "" {
		return strings.TrimRight(s.domain, "/")
	}
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	return scheme + "://" + r.Host
}
