package api

import (
	"log"
	"net/http"
)

// notifySubscribers emails every subscriber about a newly published article.
// It is best-effort: it no-ops when subscriptions are disabled or email is
// unconfigured, and logs (rather than fails) individual delivery errors.
func (h *Handler) notifySubscribers(title, slug string) {
	if h.mailer == nil || !h.mailer.Enabled() {
		return
	}
	if h.getSetting("subscriptions_enabled", "false") != "true" {
		return
	}
	subs, err := h.store.ListSubscribers()
	if err != nil {
		log.Printf("texd: list subscribers: %v", err)
		return
	}

	url := h.domain + "/" + slug
	subject := "New article: " + title
	body := "A new article was published: " + title + "\n\n" + url + "\n"

	for _, sub := range subs {
		if err := h.mailer.Send(sub.Email, subject, body); err != nil {
			log.Printf("texd: notify %s: %v", sub.Email, err)
		}
	}
}

func (h *Handler) handleListSubscribers(w http.ResponseWriter, r *http.Request) {
	subs, err := h.store.ListSubscribers()
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, subs)
}
