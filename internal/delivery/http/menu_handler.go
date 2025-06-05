package http

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/google/uuid"
)

// GetAllMenuBlocks handles GET /admin/menu-blocks
func (h *Handler) GetAllMenuBlocks(w http.ResponseWriter, r *http.Request) {
	blocks, err := h.menuUseCase.GetAllBlocks()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get menu blocks")
		return
	}

	respondWithJSON(w, http.StatusOK, blocks)
}

// CreateMenuBlock handles POST /admin/menu-blocks
func (h *Handler) CreateMenuBlock(w http.ResponseWriter, r *http.Request) {
	var block MenuBlockCreate
	if err := json.NewDecoder(r.Body).Decode(&block); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	created, err := h.menuUseCase.CreateBlock(block)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to create menu block")
		return
	}

	respondWithJSON(w, http.StatusCreated, created)
}

// UpdateMenuBlock handles PATCH /admin/menu-blocks/{id}
func (h *Handler) UpdateMenuBlock(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(r.URL.Path, "/")
	id, err := uuid.Parse(parts[3])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid menu block ID")
		return
	}

	var update MenuBlockUpdate
	if err := json.NewDecoder(r.Body).Decode(&update); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	updated, err := h.menuUseCase.UpdateBlock(id, update)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to update menu block")
		return
	}

	respondWithJSON(w, http.StatusOK, updated)
}

// DeleteMenuBlock handles DELETE /admin/menu-blocks/{id}
func (h *Handler) DeleteMenuBlock(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(r.URL.Path, "/")
	id, err := uuid.Parse(parts[3])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid menu block ID")
		return
	}

	if err := h.menuUseCase.DeleteBlock(id); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to delete menu block")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// UpdateSearchVisibility handles PATCH /admin/menu-blocks/{id}/search-visibility
func (h *Handler) UpdateSearchVisibility(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(r.URL.Path, "/")
	id, err := uuid.Parse(parts[3])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid menu block ID")
		return
	}

	var req struct {
		IsSearchable bool `json:"isSearchable"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := h.menuUseCase.UpdateSearchVisibility(id, req.IsSearchable); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to update search visibility")
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"id":           id,
		"isSearchable": req.IsSearchable,
	})
}
