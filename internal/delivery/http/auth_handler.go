package http

import (
	"encoding/json"
	"net/http"

	"rrc-bot/internal/config"
	"rrc-bot/internal/security"
	"rrc-bot/internal/security/usecase"
)

type AuthHandler struct {
	authUseCase *usecase.AuthService
	jwtSecret   string
}

func NewAuthHandler(uc *usecase.AuthService, cfg config.AuthConfig) *AuthHandler {
	return &AuthHandler{authUseCase: uc, jwtSecret: cfg.JWTSecret}
}

func (h *AuthHandler) Registry(w http.ResponseWriter, r *http.Request) {
	respondWithError(w, http.StatusNotImplemented, "Not implemented")
}

func (h *AuthHandler) Authenticate(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req security.UserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	tokens, err := h.authUseCase.Authenticate(ctx, req.Username, req.Password)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to authenticate user")
		return
	}

	respondWithJSON(w, http.StatusOK, tokens)
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {

}

func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {

}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {

}
