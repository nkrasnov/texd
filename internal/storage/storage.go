// Package storage defines texd's domain types and the Store interface that
// every persistence backend implements.
package storage

import (
	"errors"
	"time"
)

// ArticleStatus is the publication state of an article.
type ArticleStatus string

const (
	StatusDraft     ArticleStatus = "draft"
	StatusPublished ArticleStatus = "published"
)

// Sentinel errors returned by Store implementations.
var (
	ErrNotFound  = errors.New("not found")
	ErrSlugTaken = errors.New("slug already in use")
)

// Admin is the single CMS administrator.
type Admin struct {
	ID           int64     `json:"id"`
	Username     string    `json:"username"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// Article is a dated blog post.
type Article struct {
	ID              int64         `json:"id"`
	Slug            string        `json:"slug"`
	Title           string        `json:"title"`
	BodyMarkdown    string        `json:"body_markdown"`
	PreviewMarkdown string        `json:"preview_markdown"`
	Status          ArticleStatus `json:"status"`
	CategoryID      *int64        `json:"category_id"`
	Category        *Category     `json:"category"`
	Tags            []Tag         `json:"tags"`
	PublishedAt     *time.Time    `json:"published_at"`
	CreatedAt       time.Time     `json:"created_at"`
	UpdatedAt       time.Time     `json:"updated_at"`
}

// Category is a single-assignment section an article belongs to.
type Category struct {
	ID        int64     `json:"id"`
	Slug      string    `json:"slug"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

// Tag is a many-to-many label attached to articles.
type Tag struct {
	ID        int64     `json:"id"`
	Slug      string    `json:"slug"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

// Session is an authenticated CMS session; TokenHash stores the SHA-256 of the
// session token, never the token itself. CSRFToken is the synchronizer token
// the SPA echoes back in the X-CSRF-Token header on mutating requests.
type Session struct {
	TokenHash string    `json:"-"`
	AdminID   int64     `json:"admin_id"`
	CSRFToken string    `json:"-"`
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
}

// ArticleFilter narrows ListArticles. Nil fields mean "no filter".
type ArticleFilter struct {
	Status     *ArticleStatus
	CategoryID *int64
	TagID      *int64
}

// Visit is one recorded page view.
type Visit struct {
	ID        int64     `json:"id"`
	IP        string    `json:"ip"`
	Path      string    `json:"path"`
	Referrer  string    `json:"referrer"`
	UserAgent string    `json:"user_agent"`
	CreatedAt time.Time `json:"created_at"`
}

// VisitFilter narrows ListVisits.
type VisitFilter struct {
	IP    string     // substring match; empty = all
	From  *time.Time // inclusive lower bound on CreatedAt
	To    *time.Time // exclusive upper bound on CreatedAt
	Limit int        // max rows to return; 0 = default
}

// Subscriber is an email address subscribed to new-article notifications.
type Subscriber struct {
	ID        int64     `json:"id"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

// Store is the persistence interface used by the rest of texd.
type Store interface {
	// Admin
	GetAdminByUsername(username string) (*Admin, error)
	GetAdminByID(id int64) (*Admin, error)
	CreateAdmin(username, passwordHash string) (*Admin, error)
	UpdateAdminPassword(id int64, passwordHash string) error

	// Sessions
	CreateSession(s Session) error
	GetSession(tokenHash string) (*Session, error)
	DeleteSession(tokenHash string) error
	DeleteExpiredSessions(now time.Time) error

	// Articles
	ListArticles(f ArticleFilter) ([]Article, error)
	GetArticleByID(id int64) (*Article, error)
	GetArticleBySlug(slug string) (*Article, error)
	CreateArticle(a Article, tagIDs []int64) (Article, error)
	UpdateArticle(a Article, tagIDs []int64) (Article, error)
	DeleteArticle(id int64) error

	// Categories
	ListCategories() ([]Category, error)
	GetCategoryByID(id int64) (*Category, error)
	GetCategoryBySlug(slug string) (*Category, error)
	CreateCategory(c Category) (Category, error)
	UpdateCategory(c Category) (Category, error)
	DeleteCategory(id int64) error

	// Tags
	ListTags() ([]Tag, error)
	GetTagBySlug(slug string) (*Tag, error)
	CreateTag(t Tag) (Tag, error)
	UpdateTag(t Tag) (Tag, error)
	DeleteTag(id int64) error

	// Settings
	GetSetting(key string) (string, error)
	SetSetting(key, value string) error

	// Visits
	CreateVisit(v Visit) error
	ListVisits(f VisitFilter) ([]Visit, error)

	// Subscribers
	AddSubscriber(email string) (bool, error)
	ListSubscribers() ([]Subscriber, error)

	Close() error
}
