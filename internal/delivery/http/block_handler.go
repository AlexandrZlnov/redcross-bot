package http

import (
	"encoding/json"
	"log"
	"net/http"

	s "rrc-bot/internal/audit/domain"
	"rrc-bot/internal/config"
	d "rrc-bot/internal/menu/domain"

	"github.com/google/uuid"
)

type BlockHandler struct {
	uc        d.BlockUseCase
	sc        s.SearchUseCase
	jwtSecret string
}

func NewMenuBlockHandler(uc d.BlockUseCase, sc s.SearchUseCase, cfg config.AuthConfig) *BlockHandler {
	return &BlockHandler{
		uc:        uc,
		sc:        sc,
		jwtSecret: cfg.JWTSecret}
}

func (h *BlockHandler) GetAllMenuBlocks(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	blocks, err := h.uc.GetAll(ctx)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get all menu blocks.")
		return
	}

	respondWithJSON(w, http.StatusOK, blocks)
}

func (h *BlockHandler) CreateMenuBlock(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var block d.BlockCreate
	if err := json.NewDecoder(r.Body).Decode(&block); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	created, err := h.uc.Create(ctx, &block)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to create menu blocks.")
		return
	}

	respondWithJSON(w, http.StatusOK, created)
}

func (h *BlockHandler) UpdateMenuBlock(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	idStr := r.URL.Query().Get("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	var block d.BlockUpdate
	if err := json.NewDecoder(r.Body).Decode(&block); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	updated, err := h.uc.Update(ctx, id, &block)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to update menu blocks.")
		return
	}

	respondWithJSON(w, http.StatusOK, updated)
}

func (h *BlockHandler) UpdateSearchVisibility(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	idStr := r.URL.Query().Get("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	var req d.SearchUpdate
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if err := h.uc.UpdateSearchVisibility(ctx, id, req.IsSearchable); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to update menu blocks.")
		return
	}

	respondWithJSON(w, http.StatusOK, nil)

}

func (h *BlockHandler) DeleteMenuBlock(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if r.Method != http.MethodDelete {
		respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		respondWithError(w, http.StatusBadRequest, "Missing block ID")
		return
	}

	id, err := uuid.Parse(idStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid UUID format")
		return
	}

	err = h.uc.DeleteMenuBlock(ctx, id)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to delete block")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *BlockHandler) GetMenuBlocks(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	idStr := r.URL.Query().Get("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	blocks, err := h.uc.Get(ctx, id)
	if err != nil {
		log.Printf("Failed to get all menu blocks: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to get menu the block.")

		return
	}

	respondWithJSON(w, http.StatusOK, blocks)
}
