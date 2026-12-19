// Package app wires texd together: config, storage, rendering, API, and the
// HTTP/TLS servers.
package app

import (
	"crypto/rand"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/nkrasnov/texd/internal/api"
	"github.com/nkrasnov/texd/internal/auth"
	"github.com/nkrasnov/texd/internal/config"
	"github.com/nkrasnov/texd/internal/mail"
	"github.com/nkrasnov/texd/internal/render"
	"github.com/nkrasnov/texd/internal/server"
	"github.com/nkrasnov/texd/internal/sqlite"
	"github.com/nkrasnov/texd/internal/storage"
)

// Run initializes and serves texd according to cfg.
func Run(cfg config.Config) error {
	if err := os.MkdirAll(cfg.DataDir, 0o755); err != nil {
		return fmt.Errorf("create data dir: %w", err)
	}

	store, err := sqlite.Open(filepath.Join(cfg.DataDir, "texd.db"))
	if err != nil {
		return err
	}
	defer store.Close()

	if cfg.Init {
		if _, err := EnsureAdmin(store); err != nil {
			return err
		}
		fmt.Println("texd: initialized")
		return nil
	}

	if _, err := EnsureAdmin(store); err != nil {
		return err
	}

	renderer, err := render.New()
	if err != nil {
		return err
	}

	assetsDir := filepath.Join(cfg.DataDir, "assets")
	mailer := mail.New(cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUser, cfg.SMTPPass, cfg.SMTPFrom)
	apiHandler := api.New(api.Config{
		Store:     store,
		Secure:    cfg.TLS != config.TLSModeOff,
		AssetsDir: assetsDir,
		Mailer:    mailer,
		Domain:    cfg.Domain,
	})
	srv := server.New(server.Config{
		Store:     store,
		Renderer:  renderer,
		API:       apiHandler,
		AssetsDir: assetsDir,
		Domain:    cfg.Domain,
		Version:   Version,
	})

	log.Printf("texd: serving (addr=%s tls=%s domain=%q data-dir=%s)", cfg.Addr, cfg.TLS, cfg.Domain, cfg.DataDir)
	return serve(cfg, srv.Handler())
}

// EnsureAdmin creates the single admin account ("admin") with a generated
// password on first run. It returns whether the account was created.
func EnsureAdmin(store storage.Store) (bool, error) {
	if _, err := store.GetAdminByUsername("admin"); err == nil {
		return false, nil
	} else if !errors.Is(err, storage.ErrNotFound) {
		return false, err
	}

	password, err := randomPassword(20)
	if err != nil {
		return false, err
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return false, err
	}
	if _, err := store.CreateAdmin("admin", hash); err != nil {
		return false, err
	}

	fmt.Println("texd: admin username: admin")
	fmt.Printf("texd: admin password: %s\n", password)
	fmt.Println("texd: sign in at /cms and change this password under Profile")
	return true, nil
}

const passwordChars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func randomPassword(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	for i := range b {
		b[i] = passwordChars[int(b[i])%len(passwordChars)]
	}
	return string(b), nil
}
