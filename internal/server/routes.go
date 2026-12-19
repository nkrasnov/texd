package server

import (
	"errors"
	"html/template"
	"net/http"
	"net/mail"
	"strings"

	"github.com/nkrasnov/texd/internal/storage"
)

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	articles, err := s.store.ListArticles(storage.ArticleFilter{Status: publishedStatus()})
	if err != nil {
		s.serverError(w, err)
		return
	}
	data := homeData{
		baseData:             s.baseData(""),
		Articles:             s.toListItems(articles),
		SubscriptionsEnabled: s.setting("subscriptions_enabled", "false") == "true",
		SubscribeMsg:         subscribeMsg(r.URL.Query().Get("subscribed")),
	}
	s.render(w, "home", data)
}

func (s *Server) handleSlug(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	a, err := s.store.GetArticleBySlug(slug)
	if errors.Is(err, storage.ErrNotFound) {
		s.notFound(w)
		return
	}
	if err != nil {
		s.serverError(w, err)
		return
	}
	if a.Status != storage.StatusPublished {
		s.notFound(w)
		return
	}
	s.renderArticle(w, a)
}

func (s *Server) renderArticle(w http.ResponseWriter, a *storage.Article) {
	body, err := s.renderer.Markdown(a.BodyMarkdown)
	if err != nil {
		s.serverError(w, err)
		return
	}
	data := articleData{
		baseData: s.baseData(a.Title),
		Body:     template.HTML(body),
		Date:     formatDate(a.PublishedAt),
		Tags:     s.toTagViews(a.Tags),
	}
	if a.Category != nil {
		data.Category = a.Category.Name
		data.CategoryURL = "/category/" + a.Category.Slug
	}
	s.render(w, "article", data)
}

func (s *Server) handleCategory(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	cat, err := s.store.GetCategoryBySlug(slug)
	if errors.Is(err, storage.ErrNotFound) {
		s.notFound(w)
		return
	}
	if err != nil {
		s.serverError(w, err)
		return
	}
	articles, err := s.store.ListArticles(storage.ArticleFilter{
		Status:     publishedStatus(),
		CategoryID: &cat.ID,
	})
	if err != nil {
		s.serverError(w, err)
		return
	}
	data := listData{
		baseData: s.baseData(cat.Name),
		Articles: s.toListItems(articles),
	}
	s.render(w, "list", data)
}

func (s *Server) handleTag(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	tag, err := s.store.GetTagBySlug(slug)
	if errors.Is(err, storage.ErrNotFound) {
		s.notFound(w)
		return
	}
	if err != nil {
		s.serverError(w, err)
		return
	}
	articles, err := s.store.ListArticles(storage.ArticleFilter{
		Status: publishedStatus(),
		TagID:  &tag.ID,
	})
	if err != nil {
		s.serverError(w, err)
		return
	}
	data := listData{
		baseData: s.baseData(tag.Name),
		Articles: s.toListItems(articles),
	}
	s.render(w, "list", data)
}

func (s *Server) handleCategories(w http.ResponseWriter, r *http.Request) {
	cats, err := s.store.ListCategories()
	if err != nil {
		s.serverError(w, err)
		return
	}
	items := make([]categoryItem, 0, len(cats))
	for _, c := range cats {
		items = append(items, categoryItem{Name: c.Name, URL: "/category/" + c.Slug})
	}
	data := categoriesData{
		baseData:   s.baseData("Categories"),
		Categories: items,
	}
	s.render(w, "categories", data)
}

func (s *Server) handleAbout(w http.ResponseWriter, r *http.Request) {
	body, err := s.renderer.Markdown(s.setting("about_markdown", ""))
	if err != nil {
		s.serverError(w, err)
		return
	}
	data := aboutData{
		baseData: s.baseData("About"),
		Body:     template.HTML(body),
		Contacts: s.contactLinks(),
	}
	s.render(w, "about", data)
}

func (s *Server) handleSubscribe(w http.ResponseWriter, r *http.Request) {
	if s.setting("subscriptions_enabled", "false") != "true" {
		s.notFound(w)
		return
	}
	email := strings.TrimSpace(r.FormValue("email"))
	if !validEmail(email) {
		http.Redirect(w, r, "/?subscribed=invalid", http.StatusFound)
		return
	}
	created, err := s.store.AddSubscriber(email)
	if err != nil {
		s.serverError(w, err)
		return
	}
	if created {
		http.Redirect(w, r, "/?subscribed=ok", http.StatusFound)
	} else {
		http.Redirect(w, r, "/?subscribed=already", http.StatusFound)
	}
}

func validEmail(email string) bool {
	a, err := mail.ParseAddress(email)
	return err == nil && a.Address == email
}

func subscribeMsg(code string) string {
	switch code {
	case "ok":
		return "Thanks — you're subscribed!"
	case "already":
		return "You're already subscribed."
	case "invalid":
		return "Please enter a valid email address."
	default:
		return ""
	}
}
