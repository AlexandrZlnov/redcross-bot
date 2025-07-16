package http

import (
	"net/http"
)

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
