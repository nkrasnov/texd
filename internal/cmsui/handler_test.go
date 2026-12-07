package cmsui

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHandlerServesIndex(t *testing.T) {
	h := Handler()
	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d", rr.Code)
	}
	if !strings.Contains(rr.Body.String(), "texd CMS") {
		t.Errorf("index missing title: %s", rr.Body.String())
	}
}

func TestHandlerSPAFallback(t *testing.T) {
	h := Handler()
	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/articles", nil)
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), "texd CMS") {
		t.Errorf("SPA fallback failed: %d", rr.Code)
	}
}
