package api

import (
	"net/http"
	"strings"
	"testing"
)

func TestListSubscribersAPI(t *testing.T) {
	mux, store := newTestMux(t)
	createAdmin(t, store, "pw")
	cookie, _ := login(t, mux, "pw")

	if _, err := store.AddSubscriber("a@example.com"); err != nil {
		t.Fatalf("AddSubscriber: %v", err)
	}

	rr := doJSON(t, mux, http.MethodGet, "/api/subscribers", nil, map[string]string{"Cookie": sessionCookieName + "=" + cookie})
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), "a@example.com") {
		t.Fatalf("list subscribers = %d %s", rr.Code, rr.Body.String())
	}
}
