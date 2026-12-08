package transport_auth

import (
	"encoding/json"
	"errors"
	"net/http"

	core_errors "url_shorter/internal/errors"
)

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var req LoginDTORequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if req.Username == "" {
		http.Error(w, "username is required", http.StatusBadRequest)
		return
	}

	pair, err := h.service.Login(r.Context(), req.Username)
	if err != nil {
		if errors.Is(err, core_errors.ErrEmptyUsername) {
			http.Error(w, "username is required", http.StatusBadRequest)
			return
		}
		writeAuthError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, tokenDTOFromPair(pair))
}
