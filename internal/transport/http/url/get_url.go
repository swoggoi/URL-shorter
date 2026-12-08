package transport_url

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	core_errors "url_shorter/internal/errors"
)

func (h *Handler) GetUrl(w http.ResponseWriter, r *http.Request) {
	userID, ok := currentUserID(w, r)
	if !ok {
		return
	}

	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid url id", http.StatusBadRequest)
		return
	}

	urlObject, err := h.service.GetUserUrl(r.Context(), id, userID)
	if err != nil {
		if errors.Is(err, core_errors.ErrForbidden) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		http.Error(w, "url not found", http.StatusNotFound)
		return
	}

	resp := urlDTOFromDomain(urlObject)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)
}

func (h *Handler) Redirect(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid url id", http.StatusBadRequest)
		return
	}

	urlObject, err := h.service.GetUrl(r.Context(), id)
	if err != nil {
		http.Error(w, "url not found", http.StatusNotFound)
		return
	}

	if urlObject.ExpiredAt != nil && !urlObject.ExpiredAt.After(time.Now()) {
		http.Error(w, "url expired", http.StatusGone)
		return
	}

	http.Redirect(w, r, urlObject.Url, http.StatusFound)
}
