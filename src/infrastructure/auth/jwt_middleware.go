package auth

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"vitallink/src/domain/model"
)

type contextKey string

// UserContextKey is the key used to store the authenticated user in request context
const UserContextKey contextKey = "authenticated_user"

// jwtPayload represents the expected claims inside the JWT issued by the external API
type jwtPayload struct {
	Sub   string `json:"sub"`   // user ID
	Email string `json:"email"`
	Name  string `json:"name"`
	Role  string `json:"role"`
}

// JWTMiddleware validates the Bearer token from Authorization header or ?token= query param.
//
// The token is issued by the external API (medicgo.sbs). Since we don't hold their
// signing secret, we decode the payload (middle segment) without verifying the signature.
// For production, set JWT_SECRET in .env and verify with HS256.
func JWTMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tokenStr := extractToken(r)
		if tokenStr == "" {
			writeError(w, http.StatusUnauthorized, "missing or empty token")
			return
		}

		user, err := decodeJWT(tokenStr)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "invalid token: "+err.Error())
			return
		}

		ctx := context.WithValue(r.Context(), UserContextKey, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// GetUserFromContext retrieves the authenticated user from a request context.
// Returns nil if no user is present (unauthenticated request).
func GetUserFromContext(ctx context.Context) *model.User {
	user, _ := ctx.Value(UserContextKey).(*model.User)
	return user
}

// extractToken looks for a Bearer token in the Authorization header,
// then falls back to the ?token= query parameter (useful for WebSocket upgrades).
func extractToken(r *http.Request) string {
	if auth := r.Header.Get("Authorization"); strings.HasPrefix(auth, "Bearer ") {
		return strings.TrimPrefix(auth, "Bearer ")
	}
	return r.URL.Query().Get("token")
}

// decodeJWT parses the JWT payload without signature verification.
func decodeJWT(tokenStr string) (*model.User, error) {
	parts := strings.Split(tokenStr, ".")
	if len(parts) != 3 {
		return nil, errors.New("malformed token: expected 3 segments")
	}

	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, errors.New("cannot decode payload")
	}

	var claims jwtPayload
	if err := json.Unmarshal(payloadBytes, &claims); err != nil {
		return nil, errors.New("cannot parse claims")
	}

	if claims.Sub == "" {
		return nil, errors.New("missing subject claim")
	}

	role := model.UserRole(claims.Role)
	if role != model.RoleDoctor && role != model.RoleAdmin {
		role = model.RoleNurse // default to least privileged role
	}

	return &model.User{
		ID:    claims.Sub,
		Email: claims.Email,
		Name:  claims.Name,
		Role:  role,
	}, nil
}

func writeError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write([]byte(`{"error":"` + msg + `"}`))
}
