package server

import (
	"log"
	"net"
	"net/http"
	"time"

	"github.com/nkrasnov/texd/internal/storage"
)

// track records the request as a visit before serving the page. Recording is
// best-effort: a failure never affects the response.
func (s *Server) track(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.recordVisit(r)
		next(w, r)
	}
}

func (s *Server) recordVisit(r *http.Request) {
	referrer := r.Referer()
	if len(referrer) > 1024 {
		referrer = referrer[:1024]
	}
	userAgent := r.UserAgent()
	if len(userAgent) > 512 {
		userAgent = userAgent[:512]
	}
	v := storage.Visit{
		IP:        clientIP(r),
		Path:      r.URL.Path,
		Referrer:  referrer,
		UserAgent: userAgent,
		CreatedAt: time.Now().UTC(),
	}
	if err := s.store.CreateVisit(v); err != nil {
		log.Printf("texd: record visit: %v", err)
	}
}

// clientIP returns the remote address without its port.
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
