package http

import (
	"net/http"
)

// SearchMenu handles GET /search
func (h *Handler) SearchMenu(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	if query == "" {
		respondWithError(w, http.StatusBadRequest, "Search query is required")
		return
	}

	results, err := h.searchUseCase.Search(query)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to perform search")
		return
	}

	respondWithJSON(w, http.StatusOK, results)
}

// GetTopQueries handles GET /admin/search-stats/top
func (h *Handler) GetTopQueries(w http.ResponseWriter, r *http.Request) {
	stats, err := h.searchUseCase.GetTopQueries()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get top queries")
		return
	}

	respondWithJSON(w, http.StatusOK, stats)
}

// GetWorstQueries handles GET /admin/search-stats/worst
func (h *Handler) GetWorstQueries(w http.ResponseWriter, r *http.Request) {
	stats, err := h.searchUseCase.GetWorstQueries()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get worst queries")
		return
	}

	respondWithJSON(w, http.StatusOK, stats)
}
