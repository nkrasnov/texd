package sqlite

// migration is one schema version applied atomically.
type migration struct {
	version    int
	statements []string
}

// migrations is the ordered list of schema migrations. Never edit an existing
// entry; append a new one so existing databases upgrade cleanly.
var migrations = []migration{
	{version: 1, statements: []string{
		`CREATE TABLE admin (
			id            INTEGER PRIMARY KEY,
			username      TEXT NOT NULL UNIQUE,
			password_hash TEXT NOT NULL,
			created_at    TEXT NOT NULL,
			updated_at    TEXT NOT NULL
		);`,
		`CREATE TABLE categories (
			id         INTEGER PRIMARY KEY,
			slug       TEXT NOT NULL UNIQUE,
			name       TEXT NOT NULL,
			created_at TEXT NOT NULL
		);`,
		`CREATE TABLE tags (
			id         INTEGER PRIMARY KEY,
			slug       TEXT NOT NULL UNIQUE,
			name       TEXT NOT NULL,
			created_at TEXT NOT NULL
		);`,
		`CREATE TABLE articles (
			id            INTEGER PRIMARY KEY,
			slug          TEXT NOT NULL UNIQUE,
			title         TEXT NOT NULL,
			body_markdown TEXT NOT NULL,
			status        TEXT NOT NULL DEFAULT 'draft',
			category_id   INTEGER REFERENCES categories(id) ON DELETE SET NULL,
			published_at  TEXT,
			created_at    TEXT NOT NULL,
			updated_at    TEXT NOT NULL
		);`,
		`CREATE TABLE article_tags (
			article_id INTEGER NOT NULL REFERENCES articles(id) ON DELETE CASCADE,
			tag_id     INTEGER NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
			PRIMARY KEY (article_id, tag_id)
		);`,
		`CREATE TABLE sessions (
			token_hash TEXT PRIMARY KEY,
			admin_id   INTEGER NOT NULL REFERENCES admin(id) ON DELETE CASCADE,
			expires_at TEXT NOT NULL,
			created_at TEXT NOT NULL
		);`,
		`CREATE TABLE settings (
			key   TEXT PRIMARY KEY,
			value TEXT NOT NULL
		);`,
	}},
	{version: 2, statements: []string{
		`ALTER TABLE sessions ADD COLUMN csrf_token TEXT NOT NULL DEFAULT '';`,
	}},
	{version: 3, statements: []string{
		`CREATE TABLE visits (
			id         INTEGER PRIMARY KEY,
			ip         TEXT NOT NULL,
			path       TEXT NOT NULL,
			referrer   TEXT NOT NULL,
			created_at TEXT NOT NULL
		);`,
		`CREATE INDEX idx_visits_created_at ON visits (created_at);`,
	}},
	{version: 4, statements: []string{
		`ALTER TABLE visits ADD COLUMN user_agent TEXT NOT NULL DEFAULT '';`,
	}},
	{version: 5, statements: []string{
		`ALTER TABLE articles ADD COLUMN preview_markdown TEXT NOT NULL DEFAULT '';`,
	}},
	{version: 6, statements: []string{
		`CREATE TABLE subscribers (
			id         INTEGER PRIMARY KEY,
			email      TEXT NOT NULL UNIQUE,
			created_at TEXT NOT NULL
		);`,
	}},
}
