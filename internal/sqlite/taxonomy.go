package sqlite

import (
	"database/sql"
	"errors"
	"time"

	"github.com/nkrasnov/texd/internal/storage"
)

// --- Categories ---

const categoryCols = `id, slug, name, created_at`

func scanCategory(sc scanner, c *storage.Category) error {
	var createdAt string
	if err := sc.Scan(&c.ID, &c.Slug, &c.Name, &createdAt); err != nil {
		return err
	}
	t, err := parseTime(createdAt)
	if err != nil {
		return err
	}
	c.CreatedAt = t
	return nil
}

func (s *Store) ListCategories() ([]storage.Category, error) {
	rows, err := s.db.Query(`SELECT ` + categoryCols + ` FROM categories ORDER BY name ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	cats := []storage.Category{}
	for rows.Next() {
		var c storage.Category
		if err := scanCategory(rows, &c); err != nil {
			return nil, err
		}
		cats = append(cats, c)
	}
	return cats, rows.Err()
}

func (s *Store) GetCategoryByID(id int64) (*storage.Category, error) {
	return s.getCategory(`WHERE id = ?`, id)
}

func (s *Store) GetCategoryBySlug(slug string) (*storage.Category, error) {
	return s.getCategory(`WHERE slug = ?`, slug)
}

func (s *Store) getCategory(where string, arg any) (*storage.Category, error) {
	var c storage.Category
	err := scanCategory(s.db.QueryRow(`SELECT `+categoryCols+` FROM categories `+where, arg), &c)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, storage.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (s *Store) CreateCategory(c storage.Category) (storage.Category, error) {
	now := time.Now().UTC()
	res, err := s.db.Exec(`INSERT INTO categories (slug, name, created_at) VALUES (?, ?, ?)`, c.Slug, c.Name, formatTime(now))
	if isUniqueViolation(err) {
		return c, storage.ErrSlugTaken
	}
	if err != nil {
		return c, err
	}
	if c.ID, err = res.LastInsertId(); err != nil {
		return c, err
	}
	c.CreatedAt = now
	return c, nil
}

func (s *Store) UpdateCategory(c storage.Category) (storage.Category, error) {
	res, err := s.db.Exec(`UPDATE categories SET slug = ?, name = ? WHERE id = ?`, c.Slug, c.Name, c.ID)
	if isUniqueViolation(err) {
		return c, storage.ErrSlugTaken
	}
	if err != nil {
		return c, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return c, err
	}
	if n == 0 {
		return c, storage.ErrNotFound
	}
	return c, nil
}

func (s *Store) DeleteCategory(id int64) error {
	// Detach articles explicitly (the schema also has ON DELETE SET NULL).
	if _, err := s.db.Exec(`UPDATE articles SET category_id = NULL WHERE category_id = ?`, id); err != nil {
		return err
	}
	res, err := s.db.Exec(`DELETE FROM categories WHERE id = ?`, id)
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

// --- Tags ---

const tagCols = `id, slug, name, created_at`

func scanTag(sc scanner, t *storage.Tag) error {
	var createdAt string
	if err := sc.Scan(&t.ID, &t.Slug, &t.Name, &createdAt); err != nil {
		return err
	}
	ts, err := parseTime(createdAt)
	if err != nil {
		return err
	}
	t.CreatedAt = ts
	return nil
}

func (s *Store) ListTags() ([]storage.Tag, error) {
	rows, err := s.db.Query(`SELECT ` + tagCols + ` FROM tags ORDER BY name ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tags := []storage.Tag{}
	for rows.Next() {
		var t storage.Tag
		if err := scanTag(rows, &t); err != nil {
			return nil, err
		}
		tags = append(tags, t)
	}
	return tags, rows.Err()
}

func (s *Store) GetTagBySlug(slug string) (*storage.Tag, error) {
	var t storage.Tag
	err := scanTag(s.db.QueryRow(`SELECT `+tagCols+` FROM tags WHERE slug = ?`, slug), &t)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, storage.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (s *Store) CreateTag(t storage.Tag) (storage.Tag, error) {
	now := time.Now().UTC()
	res, err := s.db.Exec(`INSERT INTO tags (slug, name, created_at) VALUES (?, ?, ?)`, t.Slug, t.Name, formatTime(now))
	if isUniqueViolation(err) {
		return t, storage.ErrSlugTaken
	}
	if err != nil {
		return t, err
	}
	if t.ID, err = res.LastInsertId(); err != nil {
		return t, err
	}
	t.CreatedAt = now
	return t, nil
}

func (s *Store) UpdateTag(t storage.Tag) (storage.Tag, error) {
	res, err := s.db.Exec(`UPDATE tags SET slug = ?, name = ? WHERE id = ?`, t.Slug, t.Name, t.ID)
	if isUniqueViolation(err) {
		return t, storage.ErrSlugTaken
	}
	if err != nil {
		return t, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return t, err
	}
	if n == 0 {
		return t, storage.ErrNotFound
	}
	return t, nil
}

func (s *Store) DeleteTag(id int64) error {
	if _, err := s.db.Exec(`DELETE FROM article_tags WHERE tag_id = ?`, id); err != nil {
		return err
	}
	res, err := s.db.Exec(`DELETE FROM tags WHERE id = ?`, id)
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
