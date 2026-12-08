package api

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/nkrasnov/texd/internal/storage"
)

func TestListVisitsAPI(t *testing.T) {
	mux, store := newTestMux(t)
	createAdmin(t, store, "pw")
	cookie, _ := login(t, mux, "pw")

	now := time.Now().UTC()
	if err := store.CreateVisit(storage.Visit{IP: "1.2.3.4", Path: "/", Referrer: "https://google.com", CreatedAt: now}); err != nil {
		t.Fatalf("CreateVisit: %v", err)
	}
	if err := store.CreateVisit(storage.Visit{IP: "5.6.7.8", Path: "/about", Referrer: "", CreatedAt: now.Add(24 * time.Hour)}); err != nil {
		t.Fatalf("CreateVisit: %v", err)
	}

	hdr := map[string]string{"Cookie": sessionCookieName + "=" + cookie}

	rr := doJSON(t, mux, http.MethodGet, "/api/visits", nil, hdr)
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), "1.2.3.4") {
		t.Fatalf("list visits failed: %d", rr.Code)
	}

	rr = doJSON(t, mux, http.MethodGet, "/api/visits?ip=1.2.3", nil, hdr)
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), "1.2.3.4") || strings.Contains(rr.Body.String(), "5.6.7.8") {
		t.Errorf("ip filter failed: %s", rr.Body.String())
	}
}

func TestListVisitsEmptyReturnsArray(t *testing.T) {
	mux, store := newTestMux(t)
	createAdmin(t, store, "pw")
	cookie, _ := login(t, mux, "pw")

	rr := doJSON(t, mux, http.MethodGet, "/api/visits", nil, map[string]string{"Cookie": sessionCookieName + "=" + cookie})
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d", rr.Code)
	}
	if got := strings.TrimSpace(rr.Body.String()); !strings.HasPrefix(got, "[") {
		t.Errorf("empty list should be a JSON array, got: %s", got)
	}
}
