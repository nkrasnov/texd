// Package server wires texd's HTTP routes: the public server-rendered site
// and the CMS JSON API.
package server

import (
	"bytes"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/nkrasnov/texd/internal/api"
	"github.com/nkrasnov/texd/internal/cmsui"
	"github.com/nkrasnov/texd/internal/render"
	"github.com/nkrasnov/texd/internal/storage"
)

const dateLayout = "Jan 2, 2006"

// Config configures the Server.
type Config struct {
	Store     storage.Store
	Renderer  *render.Renderer
	API       *api.Handler
	AssetsDir string
	Domain    string // canonical base URL, e.g. "https://example.com"
	Version   string // build version, reported by /healthz
}

// Server holds the dependencies shared by all HTTP handlers.
type Server struct {
	store     storage.Store
	renderer  *render.Renderer
	api       *api.Handler
	assetsDir string
	domain    string
	version   string
}

// New returns a Server.
func New(cfg Config) *Server {
	return &Server{
		store:     cfg.Store,
		renderer:  cfg.Renderer,
		api:       cfg.API,
		assetsDir: cfg.AssetsDir,
		domain:    cfg.Domain,
		version:   cfg.Version,
	}
}

// Handler returns the full HTTP handler for the site.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", s.track(s.handleHome))
	mux.HandleFunc("GET /categories", s.track(s.handleCategories))
	mux.HandleFunc("GET /about", s.track(s.handleAbout))
	mux.HandleFunc("GET /category/{slug}", s.track(s.handleCategory))
	mux.HandleFunc("GET /tag/{slug}", s.track(s.handleTag))
	mux.HandleFunc("GET /{slug}", s.track(s.handleSlug))
	mux.HandleFunc("POST /subscribe", s.handleSubscribe)
	mux.HandleFunc("GET /feed.xml", s.handleFeed)
	mux.HandleFunc("GET /healthz", s.handleHealthz)

	mux.HandleFunc("GET /cms", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/cms/", http.StatusFound)
	})
	mux.Handle("/cms/", http.StripPrefix("/cms", cmsui.Handler()))

	if s.assetsDir != "" {
		mux.Handle("/assets/", http.StripPrefix("/assets/", http.FileServer(http.Dir(s.assetsDir))))
	}

	s.api.Register(mux)

	return mux
}

// --- view models ---

type baseData struct {
	SiteTitle       string
	SiteDescription string
	Title           string
	HighlightCSS    template.CSS
}

type listItem struct {
	Title       string
	URL         string
	Date        string
	Category    string
	CategoryURL string
	Snippet     template.HTML
}

type tagView struct {
	Name string
	URL  string
}

type homeData struct {
	baseData
	Articles             []listItem
	SubscriptionsEnabled bool
	SubscribeMsg         string
}

type articleData struct {
	baseData
	Body        template.HTML
	Date        string
	Category    string
	CategoryURL string
	Tags        []tagView
}

type listData struct {
	baseData
	Articles []listItem
}

type errorData struct {
	baseData
	Message string
}

type aboutData struct {
	baseData
	Body     template.HTML
	Contacts []contactLink
}

type contactLink struct {
	Label string
	URL   string
}

type categoryItem struct {
	Name string
	URL  string
}

type categoriesData struct {
	baseData
	Categories []categoryItem
}

// --- helpers ---

func publishedStatus() *storage.ArticleStatus {
	s := storage.StatusPublished
	return &s
}

func (s *Server) setting(key, fallback string) string {
	v, err := s.store.GetSetting(key)
	if err != nil {
		return fallback
	}
	return v
}

func (s *Server) baseData(title string) baseData {
	return baseData{
		SiteTitle:       s.setting("site_title", "texd"),
		SiteDescription: s.setting("site_description", ""),
		Title:           title,
		HighlightCSS:    template.CSS(s.renderer.HighlightCSS()),
	}
}

func (s *Server) toListItems(articles []storage.Article) []listItem {
	items := make([]listItem, 0, len(articles))
	for _, a := range articles {
		item := listItem{
			Title:   a.Title,
			URL:     "/" + a.Slug,
			Date:    formatDate(a.PublishedAt),
			Snippet: s.listBody(a),
		}
		if a.Category != nil {
			item.Category = a.Category.Name
			item.CategoryURL = "/category/" + a.Category.Slug
		}
		items = append(items, item)
	}
	return items
}

func (s *Server) toTagViews(tags []storage.Tag) []tagView {
	v := make([]tagView, 0, len(tags))
	for _, t := range tags {
		v = append(v, tagView{Name: t.Name, URL: "/tag/" + t.Slug})
	}
	return v
}

var (
	htmlTagRe  = regexp.MustCompile(`<[^>]*>`)
	preBlockRe = regexp.MustCompile(`(?s)<pre[^>]*>.*?</pre>`)
)

// snippet renders a bounded HTML preview of the markdown, preserving the
// first code block (with syntax highlighting) so code stays visible and
// distinct from the surrounding prose.
func (s *Server) snippet(md string) template.HTML {
	rendered, err := s.renderer.Markdown(md)
	if err != nil {
		return ""
	}

	if loc := preBlockRe.FindStringIndex(rendered); loc != nil {
		before := truncateWords(textOf(rendered[:loc[0]]), 250)
		code := rendered[loc[0]:loc[1]]
		after := truncateWords(textOf(rendered[loc[1]:]), 150)

		var b strings.Builder
		if before != "" {
			b.WriteString(before)
			b.WriteString("\n")
		}
		b.WriteString(code)
		if after != "" {
			b.WriteString("\n")
			b.WriteString(after)
		}
		return template.HTML(b.String())
	}

	return template.HTML(truncateWords(textOf(rendered), 500))
}

// listBody returns the HTML for an article's card: the author-written preview
// when present, otherwise an auto-generated snippet from the body.
func (s *Server) listBody(a storage.Article) template.HTML {
	if strings.TrimSpace(a.PreviewMarkdown) != "" {
		if rendered, err := s.renderer.Markdown(a.PreviewMarkdown); err == nil {
			return template.HTML(rendered)
		}
	}
	return s.snippet(a.BodyMarkdown)
}

// textOf strips HTML tags and collapses whitespace, keeping entities intact.
func textOf(s string) string {
	plain := htmlTagRe.ReplaceAllString(s, " ")
	return strings.Join(strings.Fields(plain), " ")
}

func truncateWords(s string, max int) string {
	if len(s) <= max {
		return s
	}
	s = s[:max]
	if i := strings.LastIndexByte(s, ' '); i > max/2 {
		s = s[:i]
	}
	return s
}

func (s *Server) contactLinks() []contactLink {
	var links []contactLink
	add := func(label, key, base string) {
		v := strings.TrimSpace(s.setting(key, ""))
		if v == "" {
			return
		}
		u := v
		if !strings.Contains(v, "://") && !strings.HasPrefix(v, "mailto:") {
			u = base + v
		}
		links = append(links, contactLink{Label: label, URL: u})
	}
	add("Email", "contact_email", "mailto:")
	add("GitHub", "contact_github", "https://github.com/")
	add("Twitter", "contact_twitter", "https://twitter.com/")
	add("LinkedIn", "contact_linkedin", "https://www.linkedin.com/in/")
	add("Website", "contact_website", "https://")
	return links
}

func formatDate(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Format(dateLayout)
}

func (s *Server) render(w http.ResponseWriter, name string, data any) {
	s.renderStatus(w, http.StatusOK, name, data)
}

func (s *Server) renderStatus(w http.ResponseWriter, status int, name string, data any) {
	var buf bytes.Buffer
	if err := s.renderer.Execute(&buf, name, data); err != nil {
		log.Printf("texd: render %q: %v", name, err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(buf.Bytes())
}

func (s *Server) serverError(w http.ResponseWriter, err error) {
	log.Printf("texd: %v", err)
	http.Error(w, "internal server error", http.StatusInternalServerError)
}

func (s *Server) handleHealthz(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = fmt.Fprintf(w, `{"status":"ok","version":"%s"}`, s.version)
}

func (s *Server) notFound(w http.ResponseWriter) {
	data := errorData{
		baseData: s.baseData("Not Found"),
		Message:  "The page you are looking for does not exist.",
	}
	s.renderStatus(w, http.StatusNotFound, "error", data)
}
