package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
)

type contextKey string

const claimsContextKey contextKey = "auth_claims"

// roleRequirements maps path prefixes to allowed roles.
// Admin is always allowed. If a path matches no prefix, any authenticated user can access.
var roleRequirements = map[string][]string{
	"/api/v1/settlements":      {RoleAdmin},
	"/api/v1/settlement-files": {RoleAdmin},
	"/api/v1/compliance":       {RoleAdmin},
	"/api/v1/fraud":            {RoleAdmin},
	"/api/v1/audit":            {RoleAdmin},
	"/api/v1/reporting":        {RoleAdmin},
	"/api/v1/jobs":             {RoleAdmin},
	"/api/v1/auth/users":       {RoleAdmin},
	"/api/v1/sync":             {RoleAdmin, RoleSystem},
	"/api/v1/cards":            {RoleAdmin, RoleAgent},
	"/api/v1/agents":           {RoleAdmin, RoleAgent},
	"/api/v1/float":            {RoleAdmin, RoleAgent},
	"/api/v1/merchants":        {RoleAdmin, RoleMerchant},
	"/api/v1/terminals":        {RoleAdmin},
	"/api/v1/blacklist":        {RoleAdmin},
	"/api/v1/concessions":      {RoleAdmin},
	"/api/v1/transactions":     {RoleAdmin},
}

// publicPaths are exempt from authentication.
var publicPaths = map[string]bool{
	"/health":              true,
	"/ready":               true,
	"/metrics":             true,
	"/api/v1/auth/login":   true,
	"/api/v1/auth/refresh": true,
}

// Middleware returns HTTP middleware that validates JWT tokens and enforces role-based access.
// Public paths are exempt. All other paths require a valid Bearer token.
func Middleware(jwtSecret []byte) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Skip auth for public paths
			if publicPaths[r.URL.Path] {
				next.ServeHTTP(w, r)
				return
			}

			// Extract Bearer token
			token := extractBearerToken(r)
			if token == "" {
				writeAuthError(w, http.StatusUnauthorized, "authentication required")
				return
			}

			// Validate token
			claims, err := ValidateToken(token, jwtSecret)
			if err != nil {
				status := http.StatusUnauthorized
				msg := err.Error()
				if msg == "token_expired" {
					msg = "token_expired"
				}
				writeAuthError(w, status, msg)
				return
			}

			// Only access tokens are valid for API requests
			if claims.Type != "access" {
				writeAuthError(w, http.StatusUnauthorized, "access token required")
				return
			}

			// Check role-based access
			if err := checkRoleAccess(r.URL.Path, claims.Role); err != nil {
				slog.Warn("access denied",
					"user_id", claims.UserID,
					"username", claims.Username,
					"role", claims.Role,
					"path", r.URL.Path,
					"method", r.Method)
				writeAuthError(w, http.StatusForbidden, "insufficient permissions")
				return
			}

			// Inject claims into context
			ctx := context.WithValue(r.Context(), claimsContextKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// GetClaims extracts auth claims from the request context.
func GetClaims(ctx context.Context) *Claims {
	if c, ok := ctx.Value(claimsContextKey).(*Claims); ok {
		return c
	}
	return nil
}

// checkRoleAccess verifies the user's role against the route requirements.
func checkRoleAccess(path, role string) error {
	// Admin has full access
	if role == RoleAdmin {
		return nil
	}

	// Check each prefix for role requirements
	for prefix, allowedRoles := range roleRequirements {
		if strings.HasPrefix(path, prefix) {
			for _, allowed := range allowedRoles {
				if role == allowed {
					return nil
				}
			}
			return fmt.Errorf("role %s not allowed for %s", role, path)
		}
	}

	// No prefix matched → any authenticated user can access
	return nil
}

func extractBearerToken(r *http.Request) string {
	auth := r.Header.Get("Authorization")
	if auth == "" {
		return ""
	}
	const prefix = "Bearer "
	if len(auth) < len(prefix) || !strings.EqualFold(auth[:len(prefix)], prefix) {
		return ""
	}
	return strings.TrimSpace(auth[len(prefix):])
}

func writeAuthError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
