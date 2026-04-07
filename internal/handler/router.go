package handler

import "net/http"

func NewRouter(h *LinkHandler) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /links", h.Create)
	mux.HandleFunc("GET /links", h.List)
	mux.HandleFunc("GET /links/{short_code}", h.Get)
	mux.HandleFunc("DELETE /links/{short_code}", h.Delete)
	mux.HandleFunc("GET /links/{short_code}/stats", h.Stats)

	return mux
}
