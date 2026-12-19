package api

import "net/http"

type settingsResponse struct {
	SiteTitle            string `json:"site_title"`
	SiteDescription      string `json:"site_description"`
	AboutMarkdown        string `json:"about_markdown"`
	ContactEmail         string `json:"contact_email"`
	ContactGitHub        string `json:"contact_github"`
	ContactTwitter       string `json:"contact_twitter"`
	ContactLinkedIn      string `json:"contact_linkedin"`
	ContactWebsite       string `json:"contact_website"`
	SubscriptionsEnabled bool   `json:"subscriptions_enabled"`
}

type settingsRequest struct {
	SiteTitle            *string `json:"site_title"`
	SiteDescription      *string `json:"site_description"`
	AboutMarkdown        *string `json:"about_markdown"`
	ContactEmail         *string `json:"contact_email"`
	ContactGitHub        *string `json:"contact_github"`
	ContactTwitter       *string `json:"contact_twitter"`
	ContactLinkedIn      *string `json:"contact_linkedin"`
	ContactWebsite       *string `json:"contact_website"`
	SubscriptionsEnabled *bool   `json:"subscriptions_enabled"`
}

func (h *Handler) handleGetSettings(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, settingsResponse{
		SiteTitle:            h.getSetting("site_title", "texd"),
		SiteDescription:      h.getSetting("site_description", ""),
		AboutMarkdown:        h.getSetting("about_markdown", ""),
		ContactEmail:         h.getSetting("contact_email", ""),
		ContactGitHub:        h.getSetting("contact_github", ""),
		ContactTwitter:       h.getSetting("contact_twitter", ""),
		ContactLinkedIn:      h.getSetting("contact_linkedin", ""),
		ContactWebsite:       h.getSetting("contact_website", ""),
		SubscriptionsEnabled: h.getSetting("subscriptions_enabled", "false") == "true",
	})
}

func (h *Handler) handleUpdateSettings(w http.ResponseWriter, r *http.Request) {
	var req settingsRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	updates := map[string]string{}
	if req.SiteTitle != nil {
		updates["site_title"] = *req.SiteTitle
	}
	if req.SiteDescription != nil {
		updates["site_description"] = *req.SiteDescription
	}
	if req.AboutMarkdown != nil {
		updates["about_markdown"] = *req.AboutMarkdown
	}
	if req.ContactEmail != nil {
		updates["contact_email"] = *req.ContactEmail
	}
	if req.ContactGitHub != nil {
		updates["contact_github"] = *req.ContactGitHub
	}
	if req.ContactTwitter != nil {
		updates["contact_twitter"] = *req.ContactTwitter
	}
	if req.ContactLinkedIn != nil {
		updates["contact_linkedin"] = *req.ContactLinkedIn
	}
	if req.ContactWebsite != nil {
		updates["contact_website"] = *req.ContactWebsite
	}
	if req.SubscriptionsEnabled != nil {
		updates["subscriptions_enabled"] = boolString(*req.SubscriptionsEnabled)
	}

	for k, v := range updates {
		if err := h.store.SetSetting(k, v); err != nil {
			writeStoreError(w, err)
			return
		}
	}
	w.WriteHeader(http.StatusNoContent)
}

func boolString(b bool) string {
	if b {
		return "true"
	}
	return "false"
}
