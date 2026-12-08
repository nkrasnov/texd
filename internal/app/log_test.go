package app

import (
	"bytes"
	"strings"
	"testing"
)

func TestErrorLoggerFiltersNoise(t *testing.T) {
	var buf bytes.Buffer
	l := errorLogger(&buf)

	l.Printf("http: TLS handshake error from 1.2.3.4:1: acme/autocert: missing server name")
	l.Printf("http: TLS handshake error from 1.2.3.4:1: tls: client requested unsupported application protocols ([\"acme-tls/1\"])")
	if buf.Len() != 0 {
		t.Errorf("noise should be filtered, got: %q", buf.String())
	}

	l.Printf("http: a real error")
	if !strings.Contains(buf.String(), "a real error") {
		t.Errorf("non-noise should pass through, got: %q", buf.String())
	}
}
