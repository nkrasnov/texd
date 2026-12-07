package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"time"

	"github.com/nkrasnov/texd/internal/storage"
)

// newRandomString returns n random bytes as an unpadded base64url string.
func newRandomString(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// tokenHash returns the hex SHA-256 of a session token — the value stored in
// the database instead of the token itself, so a leaked database does not leak
// usable session tokens.
func tokenHash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// SessionManager creates and looks up CMS sessions.
type SessionManager struct {
	store storage.Store
	ttl   time.Duration
}

// NewSessionManager returns a SessionManager backed by store with the given
// session lifetime.
func NewSessionManager(store storage.Store, ttl time.Duration) *SessionManager {
	return &SessionManager{store: store, ttl: ttl}
}

// Create starts a new session for adminID and returns the raw session token
// (for the cookie) and a fresh CSRF token (for the SPA header).
func (m *SessionManager) Create(adminID int64) (token, csrf string, err error) {
	token, err = newRandomString(32)
	if err != nil {
		return "", "", err
	}
	csrf, err = newRandomString(32)
	if err != nil {
		return "", "", err
	}
	now := time.Now().UTC()
	err = m.store.CreateSession(storage.Session{
		TokenHash: tokenHash(token),
		AdminID:   adminID,
		CSRFToken: csrf,
		ExpiresAt: now.Add(m.ttl),
		CreatedAt: now,
	})
	if err != nil {
		return "", "", err
	}
	return token, csrf, nil
}

// Lookup returns the session for a raw token, or storage.ErrNotFound if it is
// unknown or expired.
func (m *SessionManager) Lookup(token string) (*storage.Session, error) {
	sess, err := m.store.GetSession(tokenHash(token))
	if err != nil {
		return nil, err
	}
	if time.Now().After(sess.ExpiresAt) {
		return nil, storage.ErrNotFound
	}
	return sess, nil
}

// Delete removes the session for a raw token.
func (m *SessionManager) Delete(token string) error {
	return m.store.DeleteSession(tokenHash(token))
}
