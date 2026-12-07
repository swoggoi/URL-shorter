package transport_url

import (
	"encoding/json"
	"net/http"
	"strconv"
)

func parseQueryInt(r *http.Request, key string) (*int, error) {
	valStr := r.URL.Query().Get(key)
	if valStr == "" {
		return nil, nil
	}

	val, err := strconv.Atoi(valStr)
	if err != nil {
		return nil, err
	}

	return &val, nil
}
func (h *Handler) GetUrls(w http.ResponseWriter, r *http.Request) {

	userID, err := parseQueryInt(r, "user_id")
	if err != nil {
		http.Error(w, "invalid user_id", http.StatusBadRequest)
		return
	}
	limit, err := parseQueryInt(r, "limit")
	if err != nil {
		http.Error(w, "invalid limit", http.StatusBadRequest)
		return
	}

	offset, err := parseQueryInt(r, "offset")
	if err != nil {
		http.Error(w, "invalid offset", http.StatusBadRequest)
		return
	}
	urls, err := h.service.GetUrls(r.Context(), userID, limit, offset)
	if err != nil {
		http.Error(w, "failed to get urls", http.StatusInternalServerError)
		return
	}

	resp := urlDTOFromDomains(urls)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)
}
