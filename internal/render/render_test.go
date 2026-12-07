package render

import (
	"strings"
	"testing"
)

func TestMarkdownHeading(t *testing.T) {
	r, err := New()
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	out, err := r.Markdown("# Hello")
	if err != nil {
		t.Fatalf("Markdown: %v", err)
	}
	if !strings.Contains(out, "<h1") || !strings.Contains(out, "Hello") {
		t.Errorf("unexpected output: %s", out)
	}
}

func TestMarkdownCodeHighlight(t *testing.T) {
	r, _ := New()
	out, err := r.Markdown("```go\nfunc main() {}\n```")
	if err != nil {
		t.Fatalf("Markdown: %v", err)
	}
	if !strings.Contains(out, "chroma") {
		t.Errorf("expected syntax-highlighting markup, got: %s", out)
	}
}

func TestMarkdownEscapesRawHTML(t *testing.T) {
	r, _ := New()
	out, err := r.Markdown("<script>alert(1)</script>")
	if err != nil {
		t.Fatalf("Markdown: %v", err)
	}
	if strings.Contains(out, "<script>") {
		t.Errorf("raw HTML should be escaped, got: %s", out)
	}
}

func TestMarkdownTable(t *testing.T) {
	r, _ := New()
	out, err := r.Markdown("| A | B |\n| --- | --- |\n| 1 | 2 |")
	if err != nil {
		t.Fatalf("Markdown: %v", err)
	}
	if !strings.Contains(out, "<table>") || !strings.Contains(out, "<th>A</th>") {
		t.Errorf("expected a rendered table, got: %s", out)
	}
}

func TestMarkdownCache(t *testing.T) {
	r, _ := New()
	a, err := r.Markdown("same content")
	if err != nil {
		t.Fatalf("Markdown: %v", err)
	}
	b, err := r.Markdown("same content")
	if err != nil {
		t.Fatalf("Markdown: %v", err)
	}
	if a != b {
		t.Error("cached result should be identical")
	}
}
