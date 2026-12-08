package transport_auth

import (
	"encoding/json"
	"errors"
	"net/http"

	core_errors "url_shorter/internal/errors"
)

func writeAuthError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, core_errors.ErrInvalidToken),
		errors.Is(err, core_errors.ErrExpiredToken),
		errors.Is(err, core_errors.ErrRefreshNotFound),
		errors.Is(err, core_errors.ErrUserNotFound):
		http.Error(w, "unauthorized", http.StatusUnauthorized)
	default:
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
