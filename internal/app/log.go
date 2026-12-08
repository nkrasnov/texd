package app

import (
	"io"
	"log"
	"strings"
)

// tlsNoisePatterns are substrings of HTTP server log lines produced by
// internet scanners probing the public HTTPS port. They are expected
// rejections of malformed or unwanted TLS handshakes — not real errors — so
// they are dropped to keep logs readable.
var tlsNoisePatterns = []string{
	"missing server name",
	"unsupported application protocols",
}

// noiseFilter drops log lines containing any tlsNoisePattern.
type noiseFilter struct{ out io.Writer }

func (f noiseFilter) Write(p []byte) (int, error) {
	s := string(p)
	for _, pat := range tlsNoisePatterns {
		if strings.Contains(s, pat) {
			return len(p), nil // drop
		}
	}
	return f.out.Write(p)
}

// errorLogger returns a logger for http.Server.ErrorLog that filters scanner
// noise while forwarding everything else to out.
func errorLogger(out io.Writer) *log.Logger {
	return log.New(noiseFilter{out: out}, "", 0)
}
