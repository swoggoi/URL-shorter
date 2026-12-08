package transport_url

import (
	"errors"
	"net/http"
	"strconv"

	core_errors "url_shorter/internal/errors"
)

func (h *Handler) DeleteUrl(w http.ResponseWriter, r *http.Request) {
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

	if err := h.service.DeleteUrl(r.Context(), id, userID); err != nil {
		if errors.Is(err, core_errors.ErrForbidden) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		http.Error(w, "url not found", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
