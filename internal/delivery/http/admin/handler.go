package admin

import (
	"encoding/json"
	"log"
	"net/http"

	mn "rrc-bot/internal/delivery/http"
	d "rrc-bot/internal/menu/domain"

	"github.com/google/uuid"
)

type BlockHandler struct {
	uc d.BlockUseCase
}

func NewMenuBlockHandler(uc d.BlockUseCase) *BlockHandler {
	return &BlockHandler{uc: uc}
}

func (h *BlockHandler) GetAllMenuBlocks(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	blocks, err := h.uc.GetAll(ctx)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		log.Printf("Failed to get all menu blocks: %v", err)

		return
	}
	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(blocks)
}

func (h *BlockHandler) CreateMenuBlock(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var block mn.BlockCreate
	if err := json.NewDecoder(r.Body).Decode(&block); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	created, err := h.uc.Create(ctx, &block)

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(created)
}

func (h *BlockHandler) UpdateMenuBlock(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	idStr := r.URL.Query().Get("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	var block mn.BlockUpdate
	if err := json.NewDecoder(r.Body).Decode(&block); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	updated, err := h.uc.Update(ctx, id, &block)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(updated)
}

func (h *BlockHandler) UpdateSearchVisibility(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	idStr := r.URL.Query().Get("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	var req struct {
		IsSearchable bool `json:"isSearchable"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if err := h.uc.UpdateSearchVisibility(ctx, id, req.IsSearchable); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (h *BlockHandler) DeleteMenuBlock(w http.ResponseWriter, r *http.Request) {
	_ = r.Context()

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
		w.WriteHeader(http.StatusInternalServerError)
		log.Printf("Failed to get all menu blocks: %v", err)

		return
	}
	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(blocks)

}
