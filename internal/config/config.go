// Package config parses texd's command-line flags into a validated Config.
package config

import (
	"flag"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
)

// TLS modes accepted by -tls.
const (
	TLSModeOff      = "off"
	TLSModeAutocert = "autocert"
	TLSModeManual   = "manual"
)

// Config is the runtime configuration for a texd instance.
type Config struct {
	// Addr is the HTTP(S) listen address, e.g. ":8080".
	Addr string
	// Domain is the canonical base URL, e.g. "https://example.com".
	// Empty means absolute links fall back to the request Host.
	Domain string
	// TLS selects the TLS termination mode: off, autocert, or manual.
	TLS string
	// CertDir holds the autocert cache or the user-supplied cert/key files.
	CertDir string
	// DataDir holds the SQLite database and uploaded assets.
	DataDir string
	// Init creates the database and admin account, prints the generated
	// password, and exits instead of serving.
	Init bool
}

// Defaults returns the default configuration.
func Defaults() Config {
	return Config{
		Addr:    ":8080",
		TLS:     TLSModeOff,
		DataDir: "./data",
	}
}

// Parse parses texd's command-line flags from args (excluding the program
// name) and returns a validated Config.
func Parse(args []string) (Config, error) {
	cfg := Defaults()

	fs := flag.NewFlagSet("texd", flag.ContinueOnError)
	fs.SetOutput(io.Discard) // errors are rendered by the caller

	fs.StringVar(&cfg.Addr, "addr", cfg.Addr, "HTTP(S) listen address")
	fs.StringVar(&cfg.Domain, "domain", cfg.Domain, "canonical base URL, e.g. https://example.com")
	fs.StringVar(&cfg.TLS, "tls", cfg.TLS, "TLS mode: off, autocert, or manual")
	fs.StringVar(&cfg.CertDir, "cert-dir", "", "certificate directory (default <data-dir>/certs)")
	fs.StringVar(&cfg.DataDir, "data-dir", cfg.DataDir, "data directory for the database and assets")
	fs.BoolVar(&cfg.Init, "init", false, "initialize (create database + admin) and exit")

	if err := fs.Parse(args); err != nil {
		return Config{}, err
	}
	if fs.NArg() > 0 {
		return Config{}, fmt.Errorf("unexpected argument %q", fs.Arg(0))
	}

	// Environment variables override only flags that were not set explicitly,
	// so precedence is: command-line flag > environment variable > default.
	set := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { set[f.Name] = true })
	applyEnv(&cfg.Addr, "TEXD_ADDR", set["addr"])
	applyEnv(&cfg.Domain, "TEXD_DOMAIN", set["domain"])
	applyEnv(&cfg.TLS, "TEXD_TLS", set["tls"])
	applyEnv(&cfg.CertDir, "TEXD_CERT_DIR", set["cert-dir"])
	applyEnv(&cfg.DataDir, "TEXD_DATA_DIR", set["data-dir"])

	// CertDir defaults to a directory inside DataDir unless set explicitly.
	if cfg.CertDir == "" {
		cfg.CertDir = filepath.Join(cfg.DataDir, "certs")
	}

	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// applyEnv sets dst to the value of the named environment variable when the
// corresponding flag was not set explicitly.
func applyEnv(dst *string, name string, flagSet bool) {
	if flagSet {
		return
	}
	if v, ok := os.LookupEnv(name); ok {
		*dst = v
	}
}

// Validate reports the first problem in c, or nil if c is usable.
func (c Config) Validate() error {
	switch c.TLS {
	case TLSModeOff, TLSModeAutocert, TLSModeManual:
	default:
		return fmt.Errorf("-tls %q is invalid: must be one of %q, %q, or %q",
			c.TLS, TLSModeOff, TLSModeAutocert, TLSModeManual)
	}
	if c.Addr == "" {
		return fmt.Errorf("-addr must not be empty")
	}
	if c.DataDir == "" {
		return fmt.Errorf("-data-dir must not be empty")
	}
	if c.Domain != "" {
		u, err := url.Parse(c.Domain)
		if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
			return fmt.Errorf("-domain %q is invalid: must be an absolute URL such as https://example.com", c.Domain)
		}
	}
	if c.TLS == TLSModeAutocert && c.Domain == "" {
		return fmt.Errorf("-domain is required when -tls=autocert")
	}
	return nil
}

// Usage returns a short command-line reference.
func Usage() string {
	return `usage: texd [flags]

flags:
  -addr string      HTTP(S) listen address (default ":8080")
  -domain string    canonical base URL, e.g. "https://example.com"
  -tls string       TLS mode: off | autocert | manual (default "off")
  -cert-dir string  certificate directory (default "<data-dir>/certs")
  -data-dir string  data directory for the database and assets (default "./data")
  -init             initialize (create database + admin) and exit
`
}
