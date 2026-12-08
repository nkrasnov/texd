package slug

import "testing"

func TestSlugify(t *testing.T) {
	cases := map[string]string{
		"Hello World":       "hello-world",
		"  Hello   World  ": "hello-world",
		"Go & Rust!":        "go-rust",
		"already-a-slug":    "already-a-slug",
		"UPPER Case":        "upper-case",
		"a/b/c":             "a-b-c",
	}
	for in, want := range cases {
		if got := Slugify(in); got != want {
			t.Errorf("Slugify(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestValid(t *testing.T) {
	for _, s := range []string{"hello", "hello-world", "a1-b2"} {
		if !Valid(s) {
			t.Errorf("Valid(%q) = false, want true", s)
		}
	}
	for _, s := range []string{"", "-x", "x-", "Hello", "hello world", "a/b", "under_score"} {
		if Valid(s) {
			t.Errorf("Valid(%q) = true, want false", s)
		}
	}
}

func TestReserved(t *testing.T) {
	for _, s := range []string{"cms", "api", "category", "categories", "tag", "assets", "feed", "about", "healthz"} {
		if !Reserved(s) {
			t.Errorf("Reserved(%q) = false, want true", s)
		}
	}
	if Reserved("hello") {
		t.Error("Reserved(hello) = true, want false")
	}
}
