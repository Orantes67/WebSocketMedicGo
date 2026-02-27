package auth

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// LoginRequest is the body sent to POST /api/v1/login
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// RegisterRequest is the body sent to POST /api/v1/register
type RegisterRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"` // "nurse" | "doctor" | "admin"
}

// AuthProxy forwards authentication requests to the external MedicGo API.
// Our server never handles credentials directly — it only proxies and returns
// the external API's response (including the JWT) to the client.
type AuthProxy struct {
	baseURL    string
	httpClient *http.Client
}

func NewAuthProxy(baseURL string) *AuthProxy {
	return &AuthProxy{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// Forward proxies a request to the external API and returns:
//   - the raw JSON response body
//   - the HTTP status code from the external API
//   - any transport-level error
func (p *AuthProxy) Forward(method, path string, body interface{}) (json.RawMessage, int, error) {
	var reqBody io.Reader

	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to marshal request body: %w", err)
		}
		reqBody = bytes.NewBuffer(data)
	}

	req, err := http.NewRequest(method, p.baseURL+path, reqBody)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("external API unreachable: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, fmt.Errorf("failed to read response: %w", err)
	}

	return json.RawMessage(respBytes), resp.StatusCode, nil
}
