package transport_url

import (
	"net/http"
	"strconv"
)

func (h *Handler) DeleteUrl(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid url id", http.StatusBadRequest)
		return
	}
	if err := h.service.DeleteUrl(r.Context(), id); err != nil {
		http.Error(w, "url not found", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
