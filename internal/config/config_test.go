package config

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestParseDefaults(t *testing.T) {
	cfg, err := Parse(nil)
	if err != nil {
		t.Fatalf("Parse(nil): %v", err)
	}
	if cfg.Addr != ":8080" {
		t.Errorf("Addr = %q, want %q", cfg.Addr, ":8080")
	}
	if cfg.TLS != TLSModeOff {
		t.Errorf("TLS = %q, want %q", cfg.TLS, TLSModeOff)
	}
	if cfg.DataDir != "./data" {
		t.Errorf("DataDir = %q, want %q", cfg.DataDir, "./data")
	}
	if want := filepath.Join("./data", "certs"); cfg.CertDir != want {
		t.Errorf("CertDir = %q, want %q", cfg.CertDir, want)
	}
	if cfg.Init {
		t.Error("Init = true, want false")
	}
	if cfg.Domain != "" {
		t.Errorf("Domain = %q, want empty", cfg.Domain)
	}
}

func TestParseOverrides(t *testing.T) {
	cfg, err := Parse([]string{
		"-addr", ":9000",
		"-domain", "https://example.com",
		"-tls", "manual",
		"-cert-dir", "/etc/texd/certs",
		"-data-dir", "/srv/texd",
		"-init",
	})
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if cfg.Addr != ":9000" {
		t.Errorf("Addr = %q, want %q", cfg.Addr, ":9000")
	}
	if cfg.Domain != "https://example.com" {
		t.Errorf("Domain = %q, want %q", cfg.Domain, "https://example.com")
	}
	if cfg.TLS != TLSModeManual {
		t.Errorf("TLS = %q, want %q", cfg.TLS, TLSModeManual)
	}
	if cfg.CertDir != "/etc/texd/certs" {
		t.Errorf("CertDir = %q, want %q", cfg.CertDir, "/etc/texd/certs")
	}
	if cfg.DataDir != "/srv/texd" {
		t.Errorf("DataDir = %q, want %q", cfg.DataDir, "/srv/texd")
	}
	if !cfg.Init {
		t.Error("Init = false, want true")
	}
}

func TestParseCertDirFollowsDataDir(t *testing.T) {
	cfg, err := Parse([]string{"-data-dir", "/tmp/texd"})
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if want := filepath.Join("/tmp/texd", "certs"); cfg.CertDir != want {
		t.Errorf("CertDir = %q, want %q", cfg.CertDir, want)
	}
}

func TestParseRejectsInvalidTLS(t *testing.T) {
	_, err := Parse([]string{"-tls", "bogus"})
	if err == nil {
		t.Fatal("expected error for invalid -tls, got nil")
	}
	if !strings.Contains(err.Error(), "bogus") {
		t.Errorf("error %q does not mention the invalid value", err)
	}
}

func TestParseAutocertRequiresDomain(t *testing.T) {
	_, err := Parse([]string{"-tls", "autocert"})
	if err == nil {
		t.Fatal("expected error for autocert without -domain, got nil")
	}
}

func TestParseRejectsInvalidDomain(t *testing.T) {
	cases := []string{"example.com", "ftp://example.com", "https://", "://bad"}
	for _, d := range cases {
		_, err := Parse([]string{"-domain", d})
		if err == nil {
			t.Errorf("Parse(-domain %q): expected error, got nil", d)
		}
	}
}

func TestParseRejectsUnknownFlag(t *testing.T) {
	_, err := Parse([]string{"-nope"})
	if err == nil {
		t.Fatal("expected error for unknown flag, got nil")
	}
}

func TestParseRejectsPositionalArg(t *testing.T) {
	_, err := Parse([]string{"extra"})
	if err == nil {
		t.Fatal("expected error for positional argument, got nil")
	}
}

func TestEnvOverridesDefaults(t *testing.T) {
	t.Setenv("TEXD_ADDR", ":9999")
	t.Setenv("TEXD_DATA_DIR", "/env/data")

	cfg, err := Parse(nil)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if cfg.Addr != ":9999" {
		t.Errorf("Addr = %q, want %q (from env)", cfg.Addr, ":9999")
	}
	if cfg.DataDir != "/env/data" {
		t.Errorf("DataDir = %q, want %q (from env)", cfg.DataDir, "/env/data")
	}
}

func TestFlagBeatsEnv(t *testing.T) {
	t.Setenv("TEXD_ADDR", ":9999")

	cfg, err := Parse([]string{"-addr", ":1111"})
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if cfg.Addr != ":1111" {
		t.Errorf("Addr = %q, want %q (flag should beat env)", cfg.Addr, ":1111")
	}
}
