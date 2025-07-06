package http

import (
	"net/http"
)

func (h *Handler) GetAdminMessages(w http.ResponseWriter, r *http.Request) {
	messageType := r.URL.Query().Get("type")
	if messageType == "" {
		respondWithError(w, http.StatusBadRequest, "Message type is required")
		return
	}
	messages, err := h.adminUseCase.GetAdminMessages(messageType)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve messages")
		return
	}
	if len(messages) == 0 {
		respondWithError(w, http.StatusNotFound, "No messages found")
		return
	}

	respondWithJSON(w, http.StatusOK, messages)
}
