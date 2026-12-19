package sqlite

import (
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/nkrasnov/texd/internal/storage"
)

func newTestStore(t *testing.T) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func statusPtr(s storage.ArticleStatus) *storage.ArticleStatus { return &s }
func intPtr(v int64) *int64                                    { return &v }

func TestAdminLifecycle(t *testing.T) {
	s := newTestStore(t)

	a, err := s.CreateAdmin("admin", "hash1")
	if err != nil {
		t.Fatalf("CreateAdmin: %v", err)
	}
	if a.ID == 0 {
		t.Error("expected non-zero admin ID")
	}
	if a.CreatedAt.IsZero() || a.UpdatedAt.IsZero() {
		t.Error("expected timestamps to be set")
	}
	if byID, err := s.GetAdminByID(a.ID); err != nil || byID.Username != "admin" {
		t.Errorf("GetAdminByID = (%+v, %v)", byID, err)
	}

	got, err := s.GetAdminByUsername("admin")
	if err != nil {
		t.Fatalf("GetAdminByUsername: %v", err)
	}
	if got.PasswordHash != "hash1" {
		t.Errorf("password hash = %q, want %q", got.PasswordHash, "hash1")
	}

	if err := s.UpdateAdminPassword(a.ID, "hash2"); err != nil {
		t.Fatalf("UpdateAdminPassword: %v", err)
	}
	got, _ = s.GetAdminByUsername("admin")
	if got.PasswordHash != "hash2" {
		t.Errorf("password hash after update = %q, want %q", got.PasswordHash, "hash2")
	}

	if _, err := s.GetAdminByUsername("ghost"); !errors.Is(err, storage.ErrNotFound) {
		t.Errorf("GetAdminByUsername(ghost) error = %v, want ErrNotFound", err)
	}
}

func TestArticleCRUDAndSlugUniqueness(t *testing.T) {
	s := newTestStore(t)

	a, err := s.CreateArticle(storage.Article{
		Slug: "hello-world", Title: "Hello World", BodyMarkdown: "# hi", Status: storage.StatusDraft,
	}, nil)
	if err != nil {
		t.Fatalf("CreateArticle: %v", err)
	}
	if a.ID == 0 {
		t.Error("expected non-zero article ID")
	}
	if a.PublishedAt != nil {
		t.Error("draft should have nil PublishedAt")
	}

	got, err := s.GetArticleBySlug("hello-world")
	if err != nil || got.Title != "Hello World" {
		t.Fatalf("GetArticleBySlug = (%v, %q), want title %q", got, err, "Hello World")
	}

	if _, err := s.CreateArticle(storage.Article{Slug: "hello-world", Title: "dup"}, nil); !errors.Is(err, storage.ErrSlugTaken) {
		t.Errorf("duplicate article slug error = %v, want ErrSlugTaken", err)
	}

	a.Title = "Hello World 2"
	a.Status = storage.StatusPublished
	upd, err := s.UpdateArticle(a, nil)
	if err != nil {
		t.Fatalf("UpdateArticle: %v", err)
	}
	if upd.PublishedAt == nil {
		t.Error("published article should have PublishedAt set")
	}

	if err := s.DeleteArticle(a.ID); err != nil {
		t.Fatalf("DeleteArticle: %v", err)
	}
	if _, err := s.GetArticleByID(a.ID); !errors.Is(err, storage.ErrNotFound) {
		t.Errorf("GetArticleByID after delete error = %v, want ErrNotFound", err)
	}
}

func TestArticleTagsAndCategory(t *testing.T) {
	s := newTestStore(t)

	cat, err := s.CreateCategory(storage.Category{Slug: "go", Name: "Go"})
	if err != nil {
		t.Fatalf("CreateCategory: %v", err)
	}
	tag1, err := s.CreateTag(storage.Tag{Slug: "tutorial", Name: "Tutorial"})
	if err != nil {
		t.Fatalf("CreateTag: %v", err)
	}
	tag2, err := s.CreateTag(storage.Tag{Slug: "sqlite", Name: "SQLite"})
	if err != nil {
		t.Fatalf("CreateTag: %v", err)
	}

	a, err := s.CreateArticle(storage.Article{
		Slug: "post", Title: "Post", CategoryID: intPtr(cat.ID),
	}, []int64{tag1.ID, tag2.ID})
	if err != nil {
		t.Fatalf("CreateArticle: %v", err)
	}

	got, err := s.GetArticleByID(a.ID)
	if err != nil {
		t.Fatalf("GetArticleByID: %v", err)
	}
	if got.Category == nil || got.Category.Slug != "go" {
		t.Errorf("category = %+v, want slug %q", got.Category, "go")
	}
	if len(got.Tags) != 2 {
		t.Errorf("tag count = %d, want 2", len(got.Tags))
	}

	// Update to a single tag.
	if _, err := s.UpdateArticle(a, []int64{tag1.ID}); err != nil {
		t.Fatalf("UpdateArticle tags: %v", err)
	}
	got, _ = s.GetArticleByID(a.ID)
	if len(got.Tags) != 1 || got.Tags[0].Slug != "tutorial" {
		t.Errorf("tags after update = %+v, want single tutorial", got.Tags)
	}

	// Deleting the category detaches it from the article.
	if err := s.DeleteCategory(cat.ID); err != nil {
		t.Fatalf("DeleteCategory: %v", err)
	}
	got, _ = s.GetArticleByID(a.ID)
	if got.CategoryID != nil || got.Category != nil {
		t.Errorf("category after delete = %+v, want nil", got.Category)
	}

	// Deleting the tag removes its association.
	if err := s.DeleteTag(tag1.ID); err != nil {
		t.Fatalf("DeleteTag: %v", err)
	}
	got, _ = s.GetArticleByID(a.ID)
	if len(got.Tags) != 0 {
		t.Errorf("tags after tag delete = %+v, want empty", got.Tags)
	}
}

func TestListArticlesFilter(t *testing.T) {
	s := newTestStore(t)

	cat, _ := s.CreateCategory(storage.Category{Slug: "go", Name: "Go"})
	tag, _ := s.CreateTag(storage.Tag{Slug: "tutorial", Name: "Tutorial"})

	if _, err := s.CreateArticle(storage.Article{
		Slug: "published", Title: "P", Status: storage.StatusPublished, CategoryID: intPtr(cat.ID),
	}, []int64{tag.ID}); err != nil {
		t.Fatalf("create published: %v", err)
	}
	if _, err := s.CreateArticle(storage.Article{
		Slug: "draft", Title: "D", Status: storage.StatusDraft,
	}, nil); err != nil {
		t.Fatalf("create draft: %v", err)
	}

	all, err := s.ListArticles(storage.ArticleFilter{})
	if err != nil || len(all) != 2 {
		t.Fatalf("ListArticles(all) = (%d, %v), want 2", len(all), err)
	}

	pub, _ := s.ListArticles(storage.ArticleFilter{Status: statusPtr(storage.StatusPublished)})
	if len(pub) != 1 || pub[0].Slug != "published" {
		t.Errorf("published filter = %+v, want 1 published article", pub)
	}

	byCat, _ := s.ListArticles(storage.ArticleFilter{CategoryID: intPtr(cat.ID)})
	if len(byCat) != 1 || byCat[0].Slug != "published" {
		t.Errorf("category filter = %+v, want 1", byCat)
	}

	byTag, _ := s.ListArticles(storage.ArticleFilter{TagID: intPtr(tag.ID)})
	if len(byTag) != 1 || byTag[0].Slug != "published" {
		t.Errorf("tag filter = %+v, want 1", byTag)
	}
}

func TestSessions(t *testing.T) {
	s := newTestStore(t)
	admin, err := s.CreateAdmin("admin", "hash")
	if err != nil {
		t.Fatalf("CreateAdmin: %v", err)
	}
	now := time.Now().UTC()

	if err := s.CreateSession(storage.Session{
		TokenHash: "h1", AdminID: admin.ID, ExpiresAt: now.Add(time.Hour), CreatedAt: now,
	}); err != nil {
		t.Fatalf("CreateSession: %v", err)
	}
	if got, err := s.GetSession("h1"); err != nil || got.AdminID != admin.ID {
		t.Errorf("GetSession = (%+v, %v)", got, err)
	}

	if err := s.DeleteSession("h1"); err != nil {
		t.Fatalf("DeleteSession: %v", err)
	}
	if _, err := s.GetSession("h1"); !errors.Is(err, storage.ErrNotFound) {
		t.Errorf("GetSession after delete error = %v, want ErrNotFound", err)
	}

	// Expired session should be removed by DeleteExpiredSessions.
	if err := s.CreateSession(storage.Session{
		TokenHash: "expired", AdminID: admin.ID, ExpiresAt: now.Add(-time.Hour), CreatedAt: now,
	}); err != nil {
		t.Fatalf("CreateSession expired: %v", err)
	}
	if err := s.DeleteExpiredSessions(now); err != nil {
		t.Fatalf("DeleteExpiredSessions: %v", err)
	}
	if _, err := s.GetSession("expired"); !errors.Is(err, storage.ErrNotFound) {
		t.Errorf("GetSession(expired) error = %v, want ErrNotFound", err)
	}
}

func TestSettings(t *testing.T) {
	s := newTestStore(t)

	if err := s.SetSetting("site_title", "My Blog"); err != nil {
		t.Fatalf("SetSetting: %v", err)
	}
	v, err := s.GetSetting("site_title")
	if err != nil || v != "My Blog" {
		t.Fatalf("GetSetting = (%q, %v)", v, err)
	}

	// Upsert overwrites.
	if err := s.SetSetting("site_title", "Renamed"); err != nil {
		t.Fatalf("SetSetting overwrite: %v", err)
	}
	if v, _ = s.GetSetting("site_title"); v != "Renamed" {
		t.Errorf("site_title = %q, want %q", v, "Renamed")
	}

	if _, err := s.GetSetting("missing"); !errors.Is(err, storage.ErrNotFound) {
		t.Errorf("GetSetting(missing) error = %v, want ErrNotFound", err)
	}
}

func TestReopenAppliesMigrationsOnce(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")

	s1, err := Open(path)
	if err != nil {
		t.Fatalf("first Open: %v", err)
	}
	s1.Close()

	s2, err := Open(path)
	if err != nil {
		t.Fatalf("second Open (migrations should be idempotent): %v", err)
	}
	s2.Close()
}

func TestVisitTracking(t *testing.T) {
	s := newTestStore(t)
	now := time.Now().UTC()

	if err := s.CreateVisit(storage.Visit{IP: "1.2.3.4", Path: "/", Referrer: "https://google.com", UserAgent: "Mozilla/5.0", CreatedAt: now}); err != nil {
		t.Fatalf("CreateVisit: %v", err)
	}
	if err := s.CreateVisit(storage.Visit{IP: "5.6.7.8", Path: "/about", Referrer: "", CreatedAt: now.Add(time.Hour)}); err != nil {
		t.Fatalf("CreateVisit: %v", err)
	}

	all, err := s.ListVisits(storage.VisitFilter{})
	if err != nil || len(all) != 2 {
		t.Fatalf("ListVisits(all) = (%d, %v), want 2", len(all), err)
	}

	byIP, _ := s.ListVisits(storage.VisitFilter{IP: "1.2.3"})
	if len(byIP) != 1 || byIP[0].IP != "1.2.3.4" || byIP[0].UserAgent != "Mozilla/5.0" {
		t.Errorf("IP filter = %+v, want 1 visit from 1.2.3.4 with UA", byIP)
	}

	from := now.Add(30 * time.Minute)
	to := now.Add(90 * time.Minute)
	byTime, _ := s.ListVisits(storage.VisitFilter{From: &from, To: &to})
	if len(byTime) != 1 || byTime[0].IP != "5.6.7.8" {
		t.Errorf("time filter = %+v, want the visit at +1h", byTime)
	}
}

func TestSubscribers(t *testing.T) {
	s := newTestStore(t)

	created, err := s.AddSubscriber("a@example.com")
	if err != nil || !created {
		t.Fatalf("first add = (%v, %v), want (true, nil)", created, err)
	}
	created, err = s.AddSubscriber("a@example.com")
	if err != nil || created {
		t.Fatalf("duplicate add = (%v, %v), want (false, nil)", created, err)
	}
	if _, err := s.AddSubscriber("b@example.com"); err != nil {
		t.Fatalf("second add: %v", err)
	}

	subs, err := s.ListSubscribers()
	if err != nil || len(subs) != 2 {
		t.Fatalf("ListSubscribers = (%d, %v), want 2", len(subs), err)
	}
}
