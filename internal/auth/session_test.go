package auth

import (
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/nkrasnov/texd/internal/sqlite"
	"github.com/nkrasnov/texd/internal/storage"
)

func newTestManager(t *testing.T) (*SessionManager, storage.Store) {
	t.Helper()
	store, err := sqlite.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("sqlite.Open: %v", err)
	}
	t.Cleanup(func() { store.Close() })
	return NewSessionManager(store, time.Hour), store
}

func TestSessionCreateLookupDelete(t *testing.T) {
	m, store := newTestManager(t)

	admin, err := store.CreateAdmin("admin", "hash")
	if err != nil {
		t.Fatalf("CreateAdmin: %v", err)
	}

	token, csrf, err := m.Create(admin.ID)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if token == "" || csrf == "" {
		t.Error("token and csrf must be non-empty")
	}

	sess, err := m.Lookup(token)
	if err != nil {
		t.Fatalf("Lookup: %v", err)
	}
	if sess.AdminID != admin.ID {
		t.Errorf("AdminID = %d, want %d", sess.AdminID, admin.ID)
	}
	if sess.CSRFToken != csrf {
		t.Errorf("CSRFToken = %q, want %q", sess.CSRFToken, csrf)
	}

	if err := m.Delete(token); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := m.Lookup(token); !errors.Is(err, storage.ErrNotFound) {
		t.Errorf("Lookup after delete error = %v, want ErrNotFound", err)
	}
}
