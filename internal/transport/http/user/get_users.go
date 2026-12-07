package transport_user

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

func (h *Handler) GetUsers(w http.ResponseWriter, r *http.Request) {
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

	users, err := h.service.GetUsers(r.Context(), limit, offset)
	if err != nil {
		http.Error(w, "failed to get users", http.StatusInternalServerError)
		return
	}

	resp := userDTOFromDomains(users)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)
}
