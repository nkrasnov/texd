package app

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"golang.org/x/crypto/acme/autocert"

	"github.com/nkrasnov/texd/internal/config"
)

const shutdownTimeout = 10 * time.Second

// serve starts the HTTP/TLS server(s) and blocks until the process receives
// SIGINT/SIGTERM, then shuts down gracefully.
func serve(cfg config.Config, handler http.Handler) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	switch cfg.TLS {
	case config.TLSModeOff:
		return runServer(ctx, &http.Server{Addr: cfg.Addr, Handler: handler, ErrorLog: errorLogger(os.Stderr)})
	case config.TLSModeManual:
		return runServer(ctx, &http.Server{Addr: cfg.Addr, Handler: handler, ErrorLog: errorLogger(os.Stderr)},
			filepath.Join(cfg.CertDir, "cert.pem"),
			filepath.Join(cfg.CertDir, "key.pem"))
	case config.TLSModeAutocert:
		return serveAutocert(ctx, cfg, handler)
	default:
		return fmt.Errorf("unsupported tls mode %q", cfg.TLS)
	}
}

// runServer starts srv and blocks until ctx is cancelled (graceful shutdown)
// or the server exits on its own. If keyAndCert holds two paths, TLS is used.
func runServer(ctx context.Context, srv *http.Server, keyAndCert ...string) error {
	errCh := make(chan error, 1)
	go func() {
		var err error
		if len(keyAndCert) == 2 {
			err = srv.ListenAndServeTLS(keyAndCert[0], keyAndCert[1])
		} else {
			err = srv.ListenAndServe()
		}
		errCh <- err
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}

func serveAutocert(ctx context.Context, cfg config.Config, handler http.Handler) error {
	host := hostname(cfg.Domain)
	m := &autocert.Manager{
		Prompt:     autocert.AcceptTOS,
		HostPolicy: autocert.HostWhitelist(host),
		Cache:      autocert.DirCache(cfg.CertDir),
	}

	tlsServer := &http.Server{
		Addr:     ":443",
		Handler:  handler,
		ErrorLog: errorLogger(os.Stderr),
		TLSConfig: &tls.Config{
			GetCertificate: m.GetCertificate,
			MinVersion:     tls.VersionTLS12,
		},
	}
	httpServer := &http.Server{
		Addr:     ":80",
		ErrorLog: errorLogger(os.Stderr),
		Handler: m.HTTPHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "https://"+r.Host+r.RequestURI, http.StatusFound)
		})),
	}

	errCh := make(chan error, 1)
	go func() { errCh <- tlsServer.ListenAndServeTLS("", "") }()
	go func() {
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("texd: http challenge server: %v", err)
		}
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()
		_ = httpServer.Shutdown(shutdownCtx)
		return tlsServer.Shutdown(shutdownCtx)
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}

func hostname(domain string) string {
	u, err := url.Parse(domain)
	if err != nil {
		return domain
	}
	return u.Hostname()
}
