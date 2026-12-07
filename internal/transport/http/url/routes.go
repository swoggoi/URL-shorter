package transport_url

import "net/http"

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/urls", h.CreateUrl)
	mux.HandleFunc("GET /api/v1/urls", h.GetUrls)
	mux.HandleFunc("GET /api/v1/urls/{id}", h.GetUrl)
	mux.HandleFunc("DELETE /api/v1/urls/{id}", h.DeleteUrl)
	mux.HandleFunc("GET /{id}", h.Redirect)
}
