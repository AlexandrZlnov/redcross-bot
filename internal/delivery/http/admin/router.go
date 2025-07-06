package admin

import (
	"net/http"
)

// SetupRouter configures routes for menu block operations
func SetupRouter(handler *BlockHandler) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("/admin/blocks", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			idStr := r.URL.Query().Get("id")
			if idStr != "" {
				handler.GetMenuBlocks(w, r)
			} else {
				handler.GetAllMenuBlocks(w, r)
			}
		case http.MethodPost:
			handler.CreateMenuBlock(w, r)
		case http.MethodPatch:
			handler.UpdateMenuBlock(w, r)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/admin/blocks/search-visibility", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPatch {
			handler.UpdateSearchVisibility(w, r)
		} else {
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})

	return mux
}

//
//	// Search routes
//	mux.HandleFunc("/search", func(w http.ResponseWriter, r *http.Request) {
//		if r.Method != http.MethodGet {
//			http2.respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
//			return
//		}
//		h.SearchMenu(w, r)
//	})
//
//	// Search stats routes
//	mux.HandleFunc("/admin/search-stats/top", func(w http.ResponseWriter, r *http.Request) {
//		if r.Method != http.MethodGet {
//			http2.respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
//			return
//		}
//		h.GetTopQueries(w, r)
//	})
//
//	mux.HandleFunc("/admin/search-stats/worst", func(w http.ResponseWriter, r *http.Request) {
//		if r.Method != http.MethodGet {
//			http2.respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
//			return
//		}
//		h.GetWorstQueries(w, r)
//	})
//
//	// Registration routes
//	mux.HandleFunc("/admin/registration-requests", func(w http.ResponseWriter, r *http.Request) {
//		if r.Method != http.MethodGet {
//			http2.respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
//			return
//		}
//		h.GetRegistrationRequests(w, r)
//	})
//
//	mux.HandleFunc("/admin/registration-requests/", func(w http.ResponseWriter, r *http.Request) {
//		parts := strings.Split(r.URL.Path, "/")
//		if len(parts) < 4 {
//			http2.respondWithError(w, http.StatusNotFound, "Not found")
//			return
//		}
//
//		id := parts[3]
//		if id == "" {
//			http2.respondWithError(w, http.StatusBadRequest, "Invalid ID")
//			return
//		}
//
//		switch {
//		case strings.HasSuffix(r.URL.Path, "/approve") && r.Method == http.MethodPost:
//			h.ApproveRegistration(w, r)
//		case strings.HasSuffix(r.URL.Path, "/decline") && r.Method == http.MethodPost:
//			h.DeclineRegistration(w, r)
//		default:
//			http2.respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
//		}
//	})
//
//	// Add middleware
//	handler := h.recoveryMiddleware(h.loggingMiddleware(h.authMiddleware(mux)))
//	return handler
//}
