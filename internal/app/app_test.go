package app

import (
	"path/filepath"
	"testing"

	"github.com/nkrasnov/texd/internal/sqlite"
)

func TestEnsureAdmin(t *testing.T) {
	store, err := sqlite.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("sqlite.Open: %v", err)
	}
	defer store.Close()

	created, err := EnsureAdmin(store)
	if err != nil {
		t.Fatalf("EnsureAdmin: %v", err)
	}
	if !created {
		t.Error("first call should create the admin")
	}

	created, err = EnsureAdmin(store)
	if err != nil {
		t.Fatalf("EnsureAdmin second call: %v", err)
	}
	if created {
		t.Error("second call should not re-create the admin")
	}

	a, err := store.GetAdminByUsername("admin")
	if err != nil {
		t.Fatalf("GetAdminByUsername: %v", err)
	}
	if a.PasswordHash == "" {
		t.Error("admin password hash should be set")
	}
}

func TestHostname(t *testing.T) {
	cases := map[string]string{
		"https://example.com":     "example.com",
		"http://example.com:8080": "example.com",
	}
	for in, want := range cases {
		if got := hostname(in); got != want {
			t.Errorf("hostname(%q) = %q, want %q", in, got, want)
		}
	}
}
