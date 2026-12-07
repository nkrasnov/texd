package sqlite

import (
	"database/sql"
	"errors"
	"time"

	"github.com/nkrasnov/texd/internal/storage"
)

// --- Admin ---

func (s *Store) GetAdminByUsername(username string) (*storage.Admin, error) {
	return s.getAdmin(`WHERE username = ?`, username)
}

func (s *Store) GetAdminByID(id int64) (*storage.Admin, error) {
	return s.getAdmin(`WHERE id = ?`, id)
}

func (s *Store) getAdmin(where string, arg any) (*storage.Admin, error) {
	var a storage.Admin
	var createdAt, updatedAt string
	err := s.db.QueryRow(
		`SELECT id, username, password_hash, created_at, updated_at FROM admin `+where,
		arg,
	).Scan(&a.ID, &a.Username, &a.PasswordHash, &createdAt, &updatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, storage.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if a.CreatedAt, err = parseTime(createdAt); err != nil {
		return nil, err
	}
	if a.UpdatedAt, err = parseTime(updatedAt); err != nil {
		return nil, err
	}
	return &a, nil
}

func (s *Store) CreateAdmin(username, passwordHash string) (*storage.Admin, error) {
	now := time.Now().UTC()
	nowStr := formatTime(now)
	res, err := s.db.Exec(
		`INSERT INTO admin (username, password_hash, created_at, updated_at) VALUES (?, ?, ?, ?)`,
		username, passwordHash, nowStr, nowStr,
	)
	if err != nil {
		return nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	return &storage.Admin{
		ID:           id,
		Username:     username,
		PasswordHash: passwordHash,
		CreatedAt:    now,
		UpdatedAt:    now,
	}, nil
}

func (s *Store) UpdateAdminPassword(id int64, passwordHash string) error {
	res, err := s.db.Exec(
		`UPDATE admin SET password_hash = ?, updated_at = ? WHERE id = ?`,
		passwordHash, nowUTC(), id,
	)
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

// --- Settings ---

func (s *Store) GetSetting(key string) (string, error) {
	var v string
	err := s.db.QueryRow(`SELECT value FROM settings WHERE key = ?`, key).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return "", storage.ErrNotFound
	}
	if err != nil {
		return "", err
	}
	return v, nil
}

func (s *Store) SetSetting(key, value string) error {
	_, err := s.db.Exec(
		`INSERT INTO settings (key, value) VALUES (?, ?)
		 ON CONFLICT(key) DO UPDATE SET value = excluded.value`,
		key, value,
	)
	return err
}
