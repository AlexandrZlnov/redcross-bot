package http

import (
	"encoding/json"
	"net/http"
)

// SearchQueryStat represents search query statistics
type SearchQueryStat struct {
	Query string `json:"query"`
	Count int    `json:"count"`
}

// ErrorResponse represents a standardized error response
type ErrorResponse struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

// respondWithJSON sends a JSON response
func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	response, err := json.Marshal(payload)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}

// respondWithError sends a standardized error response
func respondWithError(w http.ResponseWriter, code int, message string) {
	var response ErrorResponse
	response.Error.Code = http.StatusText(code)
	response.Error.Message = message

	respondWithJSON(w, code, response)
}
