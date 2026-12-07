package sqlite

import (
	"database/sql"
	"errors"
	"time"

	"github.com/nkrasnov/texd/internal/storage"
)

func (s *Store) CreateSession(sess storage.Session) error {
	_, err := s.db.Exec(
		`INSERT INTO sessions (token_hash, admin_id, csrf_token, expires_at, created_at) VALUES (?, ?, ?, ?, ?)`,
		sess.TokenHash, sess.AdminID, sess.CSRFToken, formatTime(sess.ExpiresAt), formatTime(sess.CreatedAt),
	)
	return err
}

func (s *Store) GetSession(tokenHash string) (*storage.Session, error) {
	var sess storage.Session
	var expiresAt, createdAt string
	err := s.db.QueryRow(
		`SELECT token_hash, admin_id, csrf_token, expires_at, created_at FROM sessions WHERE token_hash = ?`,
		tokenHash,
	).Scan(&sess.TokenHash, &sess.AdminID, &sess.CSRFToken, &expiresAt, &createdAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, storage.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if sess.ExpiresAt, err = parseTime(expiresAt); err != nil {
		return nil, err
	}
	if sess.CreatedAt, err = parseTime(createdAt); err != nil {
		return nil, err
	}
	return &sess, nil
}

func (s *Store) DeleteSession(tokenHash string) error {
	_, err := s.db.Exec(`DELETE FROM sessions WHERE token_hash = ?`, tokenHash)
	return err
}

func (s *Store) DeleteExpiredSessions(now time.Time) error {
	_, err := s.db.Exec(`DELETE FROM sessions WHERE expires_at <= ?`, formatTime(now))
	return err
}
