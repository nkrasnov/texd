package app

import (
	"crypto/tls"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"path/filepath"

	"golang.org/x/crypto/acme/autocert"

	"github.com/nkrasnov/texd/internal/config"
)

func serve(cfg config.Config, handler http.Handler) error {
	switch cfg.TLS {
	case config.TLSModeOff:
		return (&http.Server{Addr: cfg.Addr, Handler: handler}).ListenAndServe()
	case config.TLSModeManual:
		return (&http.Server{Addr: cfg.Addr, Handler: handler}).ListenAndServeTLS(
			filepath.Join(cfg.CertDir, "cert.pem"),
			filepath.Join(cfg.CertDir, "key.pem"),
		)
	case config.TLSModeAutocert:
		return serveAutocert(cfg, handler)
	default:
		return fmt.Errorf("unsupported tls mode %q", cfg.TLS)
	}
}

// serveAutocert obtains and renews a Let's Encrypt certificate for the
// configured domain, binding :443 (TLS) and :80 (HTTP-01 challenge).
func serveAutocert(cfg config.Config, handler http.Handler) error {
	host := hostname(cfg.Domain)
	m := &autocert.Manager{
		Prompt:     autocert.AcceptTOS,
		HostPolicy: autocert.HostWhitelist(host),
		Cache:      autocert.DirCache(cfg.CertDir),
	}

	tlsServer := &http.Server{
		Addr:    ":443",
		Handler: handler,
		TLSConfig: &tls.Config{
			GetCertificate: m.GetCertificate,
			MinVersion:     tls.VersionTLS12,
		},
	}

	httpServer := &http.Server{
		Addr: ":80",
		Handler: m.HTTPHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "https://"+r.Host+r.RequestURI, http.StatusFound)
		})),
	}
	go func() {
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("texd: http challenge server: %v", err)
		}
	}()

	return tlsServer.ListenAndServeTLS("", "")
}

func hostname(domain string) string {
	u, err := url.Parse(domain)
	if err != nil {
		return domain
	}
	return u.Hostname()
}
