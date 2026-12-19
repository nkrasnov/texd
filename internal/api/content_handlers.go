package api

import (
	"fmt"
	"net/http"

	"github.com/nkrasnov/texd/internal/storage"
)

// --- Articles ---

type articleRequest struct {
	Slug            string  `json:"slug"`
	Title           string  `json:"title"`
	BodyMarkdown    string  `json:"body_markdown"`
	PreviewMarkdown string  `json:"preview_markdown"`
	Status          string  `json:"status"`
	CategoryID      *int64  `json:"category_id"`
	TagIDs          []int64 `json:"tag_ids"`
}

func (r articleRequest) toArticle() (storage.Article, []int64, error) {
	if err := validSlug(r.Slug); err != nil {
		return storage.Article{}, nil, err
	}
	if r.Title == "" {
		return storage.Article{}, nil, fmt.Errorf("title is required")
	}
	status := storage.ArticleStatus(r.Status)
	if status != storage.StatusDraft && status != storage.StatusPublished {
		return storage.Article{}, nil, fmt.Errorf("status must be %q or %q", storage.StatusDraft, storage.StatusPublished)
	}
	return storage.Article{
		Slug:            r.Slug,
		Title:           r.Title,
		BodyMarkdown:    r.BodyMarkdown,
		PreviewMarkdown: r.PreviewMarkdown,
		Status:          status,
		CategoryID:      r.CategoryID,
	}, r.TagIDs, nil
}

func (h *Handler) handleListArticles(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	var filter storage.ArticleFilter
	if s := q.Get("status"); s != "" {
		st := storage.ArticleStatus(s)
		filter.Status = &st
	}
	if s := q.Get("category_id"); s != "" {
		id, err := pathIDFromString(s)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid category_id")
			return
		}
		filter.CategoryID = &id
	}
	if s := q.Get("tag_id"); s != "" {
		id, err := pathIDFromString(s)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid tag_id")
			return
		}
		filter.TagID = &id
	}
	articles, err := h.store.ListArticles(filter)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, articles)
}

func (h *Handler) handleGetArticle(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	a, err := h.store.GetArticleByID(id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, a)
}

func (h *Handler) handleCreateArticle(w http.ResponseWriter, r *http.Request) {
	var req articleRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	a, tagIDs, err := req.toArticle()
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	created, err := h.store.CreateArticle(a, tagIDs)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	full, err := h.store.GetArticleByID(created.ID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	if full.Status == storage.StatusPublished {
		h.notifySubscribers(full.Title, full.Slug)
	}
	writeJSON(w, http.StatusCreated, full)
}

func (h *Handler) handleUpdateArticle(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	existing, err := h.store.GetArticleByID(id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	var req articleRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	a, tagIDs, err := req.toArticle()
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	// Preserve fields the editor does not send.
	a.ID = id
	a.CreatedAt = existing.CreatedAt
	a.PublishedAt = existing.PublishedAt

	if _, err := h.store.UpdateArticle(a, tagIDs); err != nil {
		writeStoreError(w, err)
		return
	}
	full, err := h.store.GetArticleByID(id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	if existing.Status != storage.StatusPublished && full.Status == storage.StatusPublished {
		h.notifySubscribers(full.Title, full.Slug)
	}
	writeJSON(w, http.StatusOK, full)
}

func (h *Handler) handleDeleteArticle(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.store.DeleteArticle(id); err != nil {
		writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
