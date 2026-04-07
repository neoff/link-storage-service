package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	log "github.com/neoff/glogi"

	"github.com/neoff/link-storage-service/internal/domain"
	"github.com/neoff/link-storage-service/internal/usecase"
)

type LinkHandler struct {
	uc *usecase.LinkUseCase
}

func NewLinkHandler(uc *usecase.LinkUseCase) *LinkHandler {
	return &LinkHandler{uc: uc}
}

type createRequest struct {
	URL string `json:"url"`
}

type createResponse struct {
	ShortCode string `json:"short_code"`
}

type getResponse struct {
	URL    string `json:"url"`
	Visits int64  `json:"visits"`
}

type statsResponse struct {
	ShortCode string `json:"short_code"`
	URL       string `json:"url"`
	Visits    int64  `json:"visits"`
	CreatedAt string `json:"created_at"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func (h *LinkHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid request body"})
		return
	}

	if req.URL == "" {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "url is required"})
		return
	}

	shortCode, err := h.uc.Create(r.Context(), req.URL)
	if err != nil {
		log.Error("failed to create link", "err", err)
		writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "internal server error"})
		return
	}

	writeJSON(w, http.StatusCreated, createResponse{ShortCode: shortCode})
}

func (h *LinkHandler) Get(w http.ResponseWriter, r *http.Request) {
	shortCode := r.PathValue("short_code")
	if shortCode == "" {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "short_code is required"})
		return
	}

	link, err := h.uc.GetByShortCode(r.Context(), shortCode)
	if err != nil {
		if errors.Is(err, domain.ErrLinkNotFound) {
			writeJSON(w, http.StatusNotFound, errorResponse{Error: "link not found"})
			return
		}
		log.Error("failed to get link", "err", err)
		writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "internal server error"})
		return
	}

	writeJSON(w, http.StatusOK, getResponse{URL: link.OriginalURL, Visits: link.Visits})
}

func (h *LinkHandler) List(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}

	links, err := h.uc.List(r.Context(), limit, offset)
	if err != nil {
		log.Error("failed to list links", "err", err)
		writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "internal server error"})
		return
	}

	writeJSON(w, http.StatusOK, links)
}

func (h *LinkHandler) Delete(w http.ResponseWriter, r *http.Request) {
	shortCode := r.PathValue("short_code")
	if shortCode == "" {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "short_code is required"})
		return
	}

	err := h.uc.Delete(r.Context(), shortCode)
	if err != nil {
		if errors.Is(err, domain.ErrLinkNotFound) {
			writeJSON(w, http.StatusNotFound, errorResponse{Error: "link not found"})
			return
		}
		log.Error("failed to delete link", "err", err)
		writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "internal server error"})
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *LinkHandler) Stats(w http.ResponseWriter, r *http.Request) {
	shortCode := r.PathValue("short_code")
	if shortCode == "" {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "short_code is required"})
		return
	}

	link, err := h.uc.GetStats(r.Context(), shortCode)
	if err != nil {
		if errors.Is(err, domain.ErrLinkNotFound) {
			writeJSON(w, http.StatusNotFound, errorResponse{Error: "link not found"})
			return
		}
		log.Error("failed to get stats", "err", err)
		writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "internal server error"})
		return
	}

	writeJSON(w, http.StatusOK, statsResponse{
		ShortCode: link.ShortCode,
		URL:       link.OriginalURL,
		Visits:    link.Visits,
		CreatedAt: link.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	})
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Error("failed to write response", "err", err)
	}
}
