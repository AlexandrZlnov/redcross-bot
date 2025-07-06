package http

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
)

type MessageToAdmin struct {
	ID     uuid.UUID `json:"id"`
	Type   string    `json:"type"` // feedback, question, problem
	Text   string    `json:"text"`
	UserID uuid.UUID `json:"userId"`
}

// MenuBlock represents a menu item in the system
type MenuBlock struct {
	ID           uuid.UUID  `json:"id"`
	Title        string     `json:"title"`
	Content      string     `json:"content"`
	ParentID     *uuid.UUID `json:"parentId,omitempty"`
	Tags         []string   `json:"tags"`
	IsSearchable bool       `json:"isSearchable"`
	CreatedAt    time.Time  `json:"createdAt"`
	UpdatedAt    time.Time  `json:"updatedAt"`
}

// MenuBlockCreate represents the data needed to create a new menu block
type MenuBlockCreate struct {
	Title        string     `json:"title" validate:"required"`
	Content      string     `json:"content,omitempty"`
	ParentID     *uuid.UUID `json:"parentId,omitempty"`
	Tags         []string   `json:"tags,omitempty"`
	IsSearchable bool       `json:"isSearchable,omitempty"`
}

// MenuBlockUpdate represents the data needed to update a menu block
type MenuBlockUpdate struct {
	Title        string   `json:"title,omitempty"`
	Content      string   `json:"content,omitempty"`
	Tags         []string `json:"tags,omitempty"`
	IsSearchable *bool    `json:"isSearchable,omitempty"`
}

// RegistrationRequest represents a user registration request
type RegistrationRequest struct {
	ID        uuid.UUID `json:"id"`
	Username  string    `json:"username"`
	Phone     string    `json:"phone"`
	CreatedAt time.Time `json:"createdAt"`
}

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

// Handler represents the HTTP handler interface
type Handler struct {
	jwtSecret           string
	adminUseCase        AdminUseCase
	menuUseCase         MenuUseCase
	userUseCase         UserUseCase
	searchUseCase       SearchUseCase
	registrationUseCase RegistrationUseCase
}

// NewHandler creates a new HTTP handler
func NewHandler(
	jwtSecret string,
	menuUseCase MenuUseCase,
	userUseCase UserUseCase,
	searchUseCase SearchUseCase,
	registrationUseCase RegistrationUseCase,
) *Handler {
	return &Handler{
		jwtSecret:           jwtSecret,
		menuUseCase:         menuUseCase,
		userUseCase:         userUseCase,
		searchUseCase:       searchUseCase,
		registrationUseCase: registrationUseCase,
	}
}

type AdminUseCase interface {
	GetAdminMessages(messageType string) ([]MessageToAdmin, error)
}

// MenuUseCase represents the menu use case interface
type MenuUseCase interface {
	GetAllBlocks() ([]MenuBlock, error)
	CreateBlock(block MenuBlockCreate) (MenuBlock, error)
	UpdateBlock(id uuid.UUID, block MenuBlockUpdate) (MenuBlock, error)
	DeleteBlock(id uuid.UUID) error
	UpdateSearchVisibility(id uuid.UUID, isSearchable bool) error
}

// UserUseCase represents the user use case interface
type UserUseCase interface {
	GetRegistrationRequests() ([]RegistrationRequest, error)
	ApproveRegistration(id uuid.UUID) error
	DeclineRegistration(id uuid.UUID, cooldownMinutes int) error
}

// SearchUseCase represents the search use case interface
type SearchUseCase interface {
	Search(query string) ([]MenuBlock, error)
	GetTopQueries() ([]SearchQueryStat, error)
	GetWorstQueries() ([]SearchQueryStat, error)
}

// RegistrationUseCase represents the registration use case interface
type RegistrationUseCase interface {
	GetActiveRequests() ([]RegistrationRequest, error)
	ApproveRequest(id uuid.UUID) error
	DeclineRequest(id uuid.UUID, cooldownMinutes int) error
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
