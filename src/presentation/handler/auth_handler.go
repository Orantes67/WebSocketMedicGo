package handler

import (
	"encoding/json"
	"net/http"

	"vitallink/src/infrastructure/auth"
)

// AuthHandler proxies login and registration to the external MedicGo API.
// It does NOT issue its own tokens — clients use the token returned by the external API
// for all subsequent requests to this server.
type AuthHandler struct {
	proxy *auth.AuthProxy
}

func NewAuthHandler(proxy *auth.AuthProxy) *AuthHandler {
	return &AuthHandler{proxy: proxy}
}

// Login godoc
// POST /api/auth/login
// Body: { "email": "...", "password": "..." }
// Returns the external API response (token on success, error on failure)
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		jsonError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var body auth.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		jsonError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	response, statusCode, err := h.proxy.Forward("POST", "/api/v1/login", body)
	if err != nil {
		jsonError(w, http.StatusServiceUnavailable, "external API unavailable: "+err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	w.Write(response)
}

// Register godoc
// POST /api/auth/register
// Body: { "name": "...", "email": "...", "password": "...", "role": "nurse|doctor|admin" }
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		jsonError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var body auth.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		jsonError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	response, statusCode, err := h.proxy.Forward("POST", "/api/v1/register", body)
	if err != nil {
		jsonError(w, http.StatusServiceUnavailable, "external API unavailable: "+err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	w.Write(response)
}

func jsonError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write([]byte(`{"error":"` + msg + `"}`))
}
