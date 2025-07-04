package http

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type scenario string

const (
	scenarioOK    scenario = "ok"
	scenarioEmpty scenario = "empty"
	scenarioError scenario = "error"
)

type enhancedMockHandler struct {
	response scenario
}

func (h *enhancedMockHandler) GetAdminMessages(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	messageType := r.URL.Query().Get("type")
	if messageType == "" {
		http.Error(w, "Message type is required", http.StatusBadRequest)
		return
	}
	switch h.response {
	case scenarioOK:
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`["msg1","msg2"]`))
	case scenarioEmpty:
		http.Error(w, "No messages found", http.StatusNotFound)
	case scenarioError:
		http.Error(w, "Failed to retrieve messages", http.StatusInternalServerError)
	}
}

func (h *enhancedMockHandler) loggingMiddleware(next http.Handler) http.Handler  { return next }
func (h *enhancedMockHandler) recoveryMiddleware(next http.Handler) http.Handler { return next }
func (h *enhancedMockHandler) authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if auth == "Bearer valid" {
			next.ServeHTTP(w, r)
		} else {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
		}
	})
}
func (h *enhancedMockHandler) SetupRouter() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/admin/messages", h.GetAdminMessages)
	handler := h.recoveryMiddleware(h.loggingMiddleware(h.authMiddleware(mux)))
	return handler
}

func TestAdminMessages_MissingType(t *testing.T) {
	h := &enhancedMockHandler{response: scenarioOK}
	router := h.SetupRouter()

	req := httptest.NewRequest(http.MethodGet, "/admin/messages", nil)
	req.Header.Set("Authorization", "Bearer valid")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestAdminMessages_EmptyResult(t *testing.T) {
	h := &enhancedMockHandler{response: scenarioEmpty}
	router := h.SetupRouter()

	req := httptest.NewRequest(http.MethodGet, "/admin/messages?type=test", nil)
	req.Header.Set("Authorization", "Bearer valid")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
}

func TestAdminMessages_InternalError(t *testing.T) {
	h := &enhancedMockHandler{response: scenarioError}
	router := h.SetupRouter()

	req := httptest.NewRequest(http.MethodGet, "/admin/messages?type=test", nil)
	req.Header.Set("Authorization", "Bearer valid")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}

func TestAdminMessages_Success(t *testing.T) {
	h := &enhancedMockHandler{response: scenarioOK}
	router := h.SetupRouter()

	req := httptest.NewRequest(http.MethodGet, "/admin/messages?type=test", nil)
	req.Header.Set("Authorization", "Bearer valid")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "msg1") {
		t.Errorf("unexpected body: %s", w.Body.String())
	}
}

func TestAdminMessages_Unauthorized(t *testing.T) {
	h := &enhancedMockHandler{response: scenarioOK}
	router := h.SetupRouter()

	req := httptest.NewRequest(http.MethodGet, "/admin/messages?type=test", nil)
	// Без заголовка Authorization
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
}

func TestAdminMessages_MethodNotAllowed(t *testing.T) {
	h := &enhancedMockHandler{response: scenarioOK}
	router := h.SetupRouter()

	req := httptest.NewRequest(http.MethodPost, "/admin/messages?type=test", nil)
	req.Header.Set("Authorization", "Bearer valid")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)
	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected 405, got %d", w.Code)
	}
}
