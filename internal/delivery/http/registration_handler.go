package http

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/google/uuid"
)

// GetRegistrationRequests handles GET /admin/registration-requests
func (h *Handler) GetRegistrationRequests(w http.ResponseWriter, r *http.Request) {
	requests, err := h.registrationUseCase.GetActiveRequests()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get registration requests")
		return
	}

	respondWithJSON(w, http.StatusOK, requests)
}

// ApproveRegistration handles POST /admin/registration-requests/{id}/approve
func (h *Handler) ApproveRegistration(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(r.URL.Path, "/")
	id, err := uuid.Parse(parts[3])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid registration request ID")
		return
	}

	if err := h.registrationUseCase.ApproveRequest(id); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to approve registration request")
		return
	}

	w.WriteHeader(http.StatusOK)
}

// DeclineRegistration handles POST /admin/registration-requests/{id}/decline
func (h *Handler) DeclineRegistration(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(r.URL.Path, "/")
	id, err := uuid.Parse(parts[3])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid registration request ID")
		return
	}

	var req struct {
		CooldownMinutes int `json:"cooldownMinutes"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := h.registrationUseCase.DeclineRequest(id, req.CooldownMinutes); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to decline registration request")
		return
	}

	w.WriteHeader(http.StatusOK)
}
