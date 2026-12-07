package transport_url

import (
	"encoding/json"
	"net/http"
	"strconv"
)

func (h *Handler) GetUrl(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid url id", http.StatusBadRequest)
		return
	}
	urlObject, err := h.service.GetUrl(r.Context(), id)
	if err != nil {
		http.Error(w, "url not found", http.StatusBadRequest)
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

	http.Redirect(w, r, urlObject.Url, http.StatusFound)
}
