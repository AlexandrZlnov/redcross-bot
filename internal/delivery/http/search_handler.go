package http

import (
	"net/http"
)

// SearchMenu handles GET /search
func (h *BlockHandler) SearchMenu(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	query := r.URL.Query().Get("query")
	if query == "" {
		respondWithError(w, http.StatusBadRequest, "Search query is required")
		return
	}

	results, err := h.sc.Search(ctx, query)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to perform search")
		return
	}

	respondWithJSON(w, http.StatusOK, results)
}

// GetTopQueries handles GET /admin/search-stats/top
func (h *BlockHandler) GetTopQueries(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	stats, err := h.sc.GetTopQueries(ctx)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get top queries")
		return
	}

	respondWithJSON(w, http.StatusOK, stats)
}

// GetWorstQueries handles GET /admin/search-stats/worst
func (h *BlockHandler) GetWorstQueries(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	stats, err := h.sc.GetWorstQueries(ctx)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get worst queries")
		return
	}

	respondWithJSON(w, http.StatusOK, stats)
}
