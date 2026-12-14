package sqlite

import (
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/nkrasnov/texd/internal/storage"
)

// articleCols lists the article columns (aliased "a") followed by the LEFT
// JOINed category columns, matching the order in scanArticle.
const articleCols = `a.id, a.slug, a.title, a.body_markdown, a.preview_markdown, a.status, a.category_id, a.published_at, a.created_at, a.updated_at`

func scanArticle(sc scanner, a *storage.Article) error {
	var status string
	var categoryID sql.NullInt64
	var publishedAt sql.NullString
	var createdAt, updatedAt string
	var catID sql.NullInt64
	var catSlug, catName, catCreatedAt sql.NullString

	if err := sc.Scan(
		&a.ID, &a.Slug, &a.Title, &a.BodyMarkdown, &a.PreviewMarkdown, &status, &categoryID,
		&publishedAt, &createdAt, &updatedAt,
		&catID, &catSlug, &catName, &catCreatedAt,
	); err != nil {
		return err
	}

	a.Status = storage.ArticleStatus(status)
	a.CategoryID = int64Ptr(categoryID)

	var err error
	if a.PublishedAt, err = parseTimePtr(publishedAt); err != nil {
		return err
	}
	if a.CreatedAt, err = parseTime(createdAt); err != nil {
		return err
	}
	if a.UpdatedAt, err = parseTime(updatedAt); err != nil {
		return err
	}

	if catID.Valid {
		c := storage.Category{ID: catID.Int64, Slug: catSlug.String, Name: catName.String}
		if c.CreatedAt, err = parseTime(catCreatedAt.String); err != nil {
			return err
		}
		a.Category = &c
	}
	return nil
}

func (s *Store) ListArticles(f storage.ArticleFilter) ([]storage.Article, error) {
	q := `SELECT ` + articleCols + `, c.id, c.slug, c.name, c.created_at
	      FROM articles a
	      LEFT JOIN categories c ON c.id = a.category_id`

	var conds []string
	var args []any
	if f.Status != nil {
		conds = append(conds, `a.status = ?`)
		args = append(args, string(*f.Status))
	}
	if f.CategoryID != nil {
		conds = append(conds, `a.category_id = ?`)
		args = append(args, *f.CategoryID)
	}
	if f.TagID != nil {
		conds = append(conds, `a.id IN (SELECT article_id FROM article_tags WHERE tag_id = ?)`)
		args = append(args, *f.TagID)
	}
	if len(conds) > 0 {
		q += ` WHERE ` + strings.Join(conds, ` AND `)
	}
	q += ` ORDER BY a.published_at DESC, a.created_at DESC`

	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	articles := []storage.Article{}
	for rows.Next() {
		var a storage.Article
		if err := scanArticle(rows, &a); err != nil {
			return nil, err
		}
		articles = append(articles, a)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	tagMap, err := s.tagsForArticles(articles)
	if err != nil {
		return nil, err
	}
	for i := range articles {
		articles[i].Tags = tagMap[articles[i].ID]
	}
	return articles, nil
}

func (s *Store) GetArticleByID(id int64) (*storage.Article, error) {
	return s.getArticle(`WHERE a.id = ?`, id)
}

func (s *Store) GetArticleBySlug(slug string) (*storage.Article, error) {
	return s.getArticle(`WHERE a.slug = ?`, slug)
}

func (s *Store) getArticle(where string, arg any) (*storage.Article, error) {
	q := `SELECT ` + articleCols + `, c.id, c.slug, c.name, c.created_at
	      FROM articles a
	      LEFT JOIN categories c ON c.id = a.category_id ` + where
	var a storage.Article
	err := scanArticle(s.db.QueryRow(q, arg), &a)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, storage.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	tagMap, err := s.tagsForArticles([]storage.Article{a})
	if err != nil {
		return nil, err
	}
	a.Tags = tagMap[a.ID]
	return &a, nil
}

// tagsForArticles returns the tags of each article keyed by article ID, using
// a single query regardless of the number of articles.
func (s *Store) tagsForArticles(articles []storage.Article) (map[int64][]storage.Tag, error) {
	m := make(map[int64][]storage.Tag)
	if len(articles) == 0 {
		return m, nil
	}

	placeholders := make([]string, len(articles))
	ids := make([]any, len(articles))
	for i, a := range articles {
		placeholders[i] = "?"
		ids[i] = a.ID
	}

	rows, err := s.db.Query(
		`SELECT at.article_id, t.id, t.slug, t.name, t.created_at
		 FROM article_tags at
		 JOIN tags t ON t.id = at.tag_id
		 WHERE at.article_id IN (`+strings.Join(placeholders, ",")+`)`,
		ids...,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var articleID int64
		var t storage.Tag
		var createdAt string
		if err := rows.Scan(&articleID, &t.ID, &t.Slug, &t.Name, &createdAt); err != nil {
			return nil, err
		}
		if t.CreatedAt, err = parseTime(createdAt); err != nil {
			return nil, err
		}
		m[articleID] = append(m[articleID], t)
	}
	return m, rows.Err()
}

func (s *Store) CreateArticle(a storage.Article, tagIDs []int64) (storage.Article, error) {
	now := time.Now().UTC()
	nowStr := formatTime(now)

	tx, err := s.db.Begin()
	if err != nil {
		return a, err
	}
	defer tx.Rollback()

	taken, err := slugTaken(tx, a.Slug, 0)
	if err != nil {
		return a, err
	}
	if taken {
		return a, storage.ErrSlugTaken
	}

	a.CreatedAt = now
	a.UpdatedAt = now
	if a.Status == storage.StatusPublished && a.PublishedAt == nil {
		a.PublishedAt = &now
	}

	res, err := tx.Exec(
		`INSERT INTO articles (slug, title, body_markdown, preview_markdown, status, category_id, published_at, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		a.Slug, a.Title, a.BodyMarkdown, a.PreviewMarkdown, string(a.Status), nullInt64(a.CategoryID), nullString(a.PublishedAt), nowStr, nowStr,
	)
	if err != nil {
		return a, err
	}
	if a.ID, err = res.LastInsertId(); err != nil {
		return a, err
	}

	if err := setArticleTags(tx, a.ID, tagIDs); err != nil {
		return a, err
	}
	if err := tx.Commit(); err != nil {
		return a, err
	}
	return a, nil
}

func (s *Store) UpdateArticle(a storage.Article, tagIDs []int64) (storage.Article, error) {
	now := time.Now().UTC()
	nowStr := formatTime(now)

	tx, err := s.db.Begin()
	if err != nil {
		return a, err
	}
	defer tx.Rollback()

	taken, err := slugTaken(tx, a.Slug, a.ID)
	if err != nil {
		return a, err
	}
	if taken {
		return a, storage.ErrSlugTaken
	}

	if a.Status == storage.StatusPublished && a.PublishedAt == nil {
		a.PublishedAt = &now
	}
	a.UpdatedAt = now

	res, err := tx.Exec(
		`UPDATE articles
		 SET slug = ?, title = ?, body_markdown = ?, preview_markdown = ?, status = ?, category_id = ?, published_at = ?, updated_at = ?
		 WHERE id = ?`,
		a.Slug, a.Title, a.BodyMarkdown, a.PreviewMarkdown, string(a.Status), nullInt64(a.CategoryID), nullString(a.PublishedAt), nowStr, a.ID,
	)
	if err != nil {
		return a, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return a, err
	}
	if n == 0 {
		return a, storage.ErrNotFound
	}

	if err := setArticleTags(tx, a.ID, tagIDs); err != nil {
		return a, err
	}
	if err := tx.Commit(); err != nil {
		return a, err
	}
	return a, nil
}

func (s *Store) DeleteArticle(id int64) error {
	if _, err := s.db.Exec(`DELETE FROM article_tags WHERE article_id = ?`, id); err != nil {
		return err
	}
	res, err := s.db.Exec(`DELETE FROM articles WHERE id = ?`, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return storage.ErrNotFound
	}
	return nil
}

func setArticleTags(tx *sql.Tx, articleID int64, tagIDs []int64) error {
	if _, err := tx.Exec(`DELETE FROM article_tags WHERE article_id = ?`, articleID); err != nil {
		return err
	}
	seen := make(map[int64]struct{}, len(tagIDs))
	for _, tid := range tagIDs {
		if _, dup := seen[tid]; dup {
			continue
		}
		seen[tid] = struct{}{}
		if _, err := tx.Exec(`INSERT INTO article_tags (article_id, tag_id) VALUES (?, ?)`, articleID, tid); err != nil {
			return err
		}
	}
	return nil
}
