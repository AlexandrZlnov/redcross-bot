package http

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// SetupRouter configures routes for menu block operations
func SetupRouter(mux *http.ServeMux, handler *BlockHandler) *http.ServeMux {

	// Endpoint для Prometheus метрик
	mux.Handle("/metrics", promhttp.Handler())

	adminRoutes := map[string]http.HandlerFunc{
		"/admin/blocks": func(w http.ResponseWriter, r *http.Request) {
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
			case http.MethodDelete:
				handler.DeleteMenuBlock(w, r)
			default:
				respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
			}
		},
		"/admin/blocks/search-visibility": func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodPatch {
				handler.UpdateSearchVisibility(w, r)
			} else {
				respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
			}
		},
		"/admin/search-stats/top": func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet {
				respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
				return
			}
			handler.GetTopQueries(w, r)
		},
		"/admin/search-stats/worst": func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet {
				respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
				return
			}
			handler.GetWorstQueries(w, r)
		},
	}

	for path, handlerFunc := range adminRoutes {
		mux.Handle(path,
			chainMiddleware(handlerFunc,
				handler.recoveryMiddleware,
				handler.loggingMiddleware,
				//handler.authMiddleware, // вот здесь применяется проверка токена
			),
		)
	}

	return mux
}

func SetupRouterAuth(mux *http.ServeMux, handler *AuthHandler) *http.ServeMux {
	mux.HandleFunc("/auth/register", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}
		handler.Registry(w, r)
	})

	mux.HandleFunc("/auth", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}
		handler.Authenticate(w, r)
	})

	mux.HandleFunc("/auth/logout", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}
		handler.Logout(w, r)
	})

	mux.HandleFunc("/auth/refresh", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}
		handler.Refresh(w, r)
	})

	mux.HandleFunc("/auth/me", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}

		handler.Me(w, r)
	})

	return mux
}
