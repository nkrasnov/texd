// Package render converts Markdown to HTML with syntax highlighting and
// executes the site's Go HTML templates.
package render

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"html/template"
	"sync"

	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/alecthomas/chroma/v2/styles"
	"github.com/yuin/goldmark"
	highlighting "github.com/yuin/goldmark-highlighting/v2"
	"github.com/yuin/goldmark/extension"
)

// Renderer converts Markdown to HTML and renders page templates.
type Renderer struct {
	md           goldmark.Markdown
	tmpl         *template.Template
	highlightCSS string

	mu    sync.Mutex
	cache map[string]string
	max   int
}

// New returns a Renderer with templates parsed and a bounded
// content-addressed cache for Markdown conversion.
func New() (*Renderer, error) {
	tmpl, err := loadTemplates()
	if err != nil {
		return nil, err
	}
	r := &Renderer{
		md: goldmark.New(
			goldmark.WithExtensions(
				extension.GFM,
				highlighting.NewHighlighting(
					highlighting.WithStyle("github"),
					highlighting.WithFormatOptions(chromahtml.WithClasses(true)),
				),
			),
		),
		tmpl:  tmpl,
		cache: make(map[string]string),
		max:   512,
	}
	r.highlightCSS = renderHighlightCSS()
	return r, nil
}

// HighlightCSS returns the CSS for the syntax-highlighting theme, to be
// inlined once per page.
func (r *Renderer) HighlightCSS() string { return r.highlightCSS }

// Markdown converts src to HTML, caching by src's SHA-256 so identical bodies
// are rendered once and edits naturally produce a new cache entry.
func (r *Renderer) Markdown(src string) (string, error) {
	key := sha256Hex(src)
	if v, ok := r.cacheGet(key); ok {
		return v, nil
	}
	var buf bytes.Buffer
	if err := r.md.Convert([]byte(src), &buf); err != nil {
		return "", err
	}
	out := buf.String()
	r.cacheSet(key, out)
	return out, nil
}

func (r *Renderer) cacheGet(key string) (string, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	v, ok := r.cache[key]
	return v, ok
}

func (r *Renderer) cacheSet(key, value string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.cache) >= r.max {
		r.cache = make(map[string]string, r.max)
	}
	r.cache[key] = value
}

func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func renderHighlightCSS() string {
	style := styles.Get("github")
	if style == nil {
		style = styles.Fallback
	}
	formatter := chromahtml.New(chromahtml.WithClasses(true))
	var buf bytes.Buffer
	_ = formatter.WriteCSS(&buf, style)
	return buf.String()
}
