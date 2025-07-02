package http

import (
	"net/http"
	"rrc-bot/internal/telegram/auth"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

// SetupRouter configures all routes for the application
func (h *Handler) SetupRouter() http.Handler {
	mux := http.NewServeMux()

	// Menu routes
	mux.HandleFunc("/admin/messages", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}
		h.GetAdminMessages(w, r)
	})

	mux.HandleFunc("/admin/menu-blocks", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			h.GetAllMenuBlocks(w, r)
		case http.MethodPost:
			h.CreateMenuBlock(w, r)
		default:
			respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
	})

	mux.HandleFunc("/admin/menu-blocks/", func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Split(r.URL.Path, "/")
		if len(parts) < 4 {
			respondWithError(w, http.StatusNotFound, "Not found")
			return
		}

		id := parts[3]
		if id == "" {
			respondWithError(w, http.StatusBadRequest, "Invalid ID")
			return
		}

		switch {
		case strings.HasSuffix(r.URL.Path, "/search-visibility") && r.Method == http.MethodPatch:
			h.UpdateSearchVisibility(w, r)
		case r.Method == http.MethodPatch:
			h.UpdateMenuBlock(w, r)
		case r.Method == http.MethodDelete:
			h.DeleteMenuBlock(w, r)
		default:
			respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
	})

	// Search routes
	mux.HandleFunc("/search", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}
		h.SearchMenu(w, r)
	})

	// Search stats routes
	mux.HandleFunc("/admin/search-stats/top", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}
		h.GetTopQueries(w, r)
	})

	mux.HandleFunc("/admin/search-stats/worst", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}
		h.GetWorstQueries(w, r)
	})

	// Registration routes
	mux.HandleFunc("/admin/registration-requests", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}
		h.GetRegistrationRequests(w, r)
	})

	mux.HandleFunc("/admin/registration-requests/", func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Split(r.URL.Path, "/")
		if len(parts) < 4 {
			respondWithError(w, http.StatusNotFound, "Not found")
			return
		}

		id := parts[3]
		if id == "" {
			respondWithError(w, http.StatusBadRequest, "Invalid ID")
			return
		}

		switch {
		case strings.HasSuffix(r.URL.Path, "/approve") && r.Method == http.MethodPost:
			h.ApproveRegistration(w, r)
		case strings.HasSuffix(r.URL.Path, "/decline") && r.Method == http.MethodPost:
			h.DeclineRegistration(w, r)
		default:
			respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
	})

	// Add middleware
	handler := h.recoveryMiddleware(h.loggingMiddleware(h.authMiddleware(mux)))
	return handler
}

// loggingMiddleware logs all HTTP requests
func (h *Handler) loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// TODO: Implement logging middleware
		next.ServeHTTP(w, r)
	})
}

// recoveryMiddleware recovers from panics
func (h *Handler) recoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				respondWithError(w, http.StatusInternalServerError, "Internal server error")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func (h *Handler) authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			respondWithError(w, http.StatusUnauthorized, "Missing or invalid Authorization header")
			return
		}
		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")

		claims := &auth.Claims{}
		token, err := jwt.ParseWithClaims(tokenStr, claims, func(token *jwt.Token) (interface{}, error) {
			return []byte(h.jwtSecret), nil
		})
		if err != nil || !token.Valid {
			respondWithError(w, http.StatusUnauthorized, "Invalid token")
			return
		}

		next.ServeHTTP(w, r)
	})
}
