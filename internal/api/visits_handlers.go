package api

import (
	"net/http"
	"time"

	"github.com/nkrasnov/texd/internal/storage"
)

func (h *Handler) handleListVisits(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	filter := storage.VisitFilter{
		IP:    q.Get("ip"),
		Limit: 1000,
	}

	if d := q.Get("date"); d != "" {
		t, err := time.Parse("2006-01-02", d)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid date")
			return
		}
		from := t
		to := t.AddDate(0, 0, 1)
		filter.From = &from
		filter.To = &to
	}

	visits, err := h.store.ListVisits(filter)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, visits)
}
