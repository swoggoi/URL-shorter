package transport_user

import (
	"encoding/json"
	"net/http"
	"strconv"
)

func (h *Handler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid user id", http.StatusBadRequest)
		return
	}

	if !requireSelf(w, r, id) {
		return
	}

	var req UpdateUserDTORequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if req.Username == "" {
		http.Error(w, "username is required", http.StatusBadRequest)
		return
	}

	updatedUser, err := h.service.UpdateUser(r.Context(), id, req.toDomain())
	if err != nil {
		http.Error(w, "user not found", http.StatusNotFound)
		return
	}

	resp := userDTOFromDomain(updatedUser)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)
}
