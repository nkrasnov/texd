package feed

import (
	"strings"
	"testing"
	"time"
)

func TestBuild(t *testing.T) {
	out, err := Build("My Site", "desc", "https://example.com", []Item{
		{
			Title:       "Post",
			Link:        "https://example.com/post",
			PubDate:     time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
			Description: "<p>hi</p>",
		},
	})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	s := string(out)
	for _, want := range []string{
		`<rss version="2.0">`,
		"<title>My Site</title>",
		"<link>https://example.com/post</link>",
		"&lt;p&gt;hi&lt;/p&gt;",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("feed missing %q in:\n%s", want, s)
		}
	}
}
