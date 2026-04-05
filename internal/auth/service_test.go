package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestLoginValidation(t *testing.T) {
	svc := NewService(nil, []byte("test-secret-key!"))

	tests := []struct {
		name    string
		req     LoginRequest
		wantErr string
	}{
		{name: "empty username", req: LoginRequest{Password: "pass"}, wantErr: "username is required"},
		{name: "empty password", req: LoginRequest{Username: "admin"}, wantErr: "password is required"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.Login(context.Background(), tt.req)
			if err == nil {
				t.Fatal("expected error")
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected %q, got %q", tt.wantErr, err.Error())
			}
		})
	}
}

func TestRefreshValidation(t *testing.T) {
	svc := NewService(nil, []byte("test-secret-key!"))

	_, err := svc.Refresh(context.Background(), RefreshRequest{RefreshToken: ""})
	if err == nil {
		t.Fatal("expected error for empty refresh token")
	}
	if !strings.Contains(err.Error(), "refresh_token is required") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestCreateUserValidation(t *testing.T) {
	svc := NewService(nil, []byte("test-secret-key!"))

	tests := []struct {
		name    string
		req     CreateUserRequest
		wantErr string
	}{
		{name: "empty username", req: CreateUserRequest{Password: "password123", Role: "admin"}, wantErr: "username is required"},
		{name: "empty password", req: CreateUserRequest{Username: "test", Role: "admin"}, wantErr: "password is required"},
		{name: "short password", req: CreateUserRequest{Username: "test", Password: "short", Role: "admin"}, wantErr: "at least 8 characters"},
		{name: "invalid role", req: CreateUserRequest{Username: "test", Password: "password123", Role: "superadmin"}, wantErr: "invalid role"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.CreateUser(context.Background(), tt.req)
			if err == nil {
				t.Fatal("expected error")
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected %q, got %q", tt.wantErr, err.Error())
			}
		})
	}
}

func TestJWTSignAndValidate(t *testing.T) {
	secret := []byte("test-jwt-secret!")

	claims := Claims{
		UserID:   42,
		Username: "testuser",
		Role:     RoleAdmin,
		Type:     "access",
		IssuedAt: time.Now().Unix(),
		Expires:  time.Now().Add(15 * time.Minute).Unix(),
	}

	token, err := signToken(claims, secret)
	if err != nil {
		t.Fatalf("signing token: %v", err)
	}
	if token == "" {
		t.Fatal("expected non-empty token")
	}

	parsed, err := ValidateToken(token, secret)
	if err != nil {
		t.Fatalf("validating token: %v", err)
	}
	if parsed.UserID != 42 {
		t.Fatalf("expected user_id 42, got %d", parsed.UserID)
	}
	if parsed.Username != "testuser" {
		t.Fatalf("expected username testuser, got %s", parsed.Username)
	}
	if parsed.Role != RoleAdmin {
		t.Fatalf("expected role admin, got %s", parsed.Role)
	}
	if parsed.Type != "access" {
		t.Fatalf("expected type access, got %s", parsed.Type)
	}
}

func TestJWTExpiredToken(t *testing.T) {
	secret := []byte("test-jwt-secret!")

	claims := Claims{
		UserID:   1,
		Username: "expired",
		Role:     RoleAdmin,
		Type:     "access",
		IssuedAt: time.Now().Add(-2 * time.Hour).Unix(),
		Expires:  time.Now().Add(-1 * time.Hour).Unix(),
	}

	token, err := signToken(claims, secret)
	if err != nil {
		t.Fatalf("signing token: %v", err)
	}

	_, err = ValidateToken(token, secret)
	if err == nil {
		t.Fatal("expected error for expired token")
	}
	if !strings.Contains(err.Error(), "token_expired") {
		t.Fatalf("expected token_expired error, got %q", err.Error())
	}
}

func TestJWTInvalidSignature(t *testing.T) {
	secret := []byte("test-jwt-secret!")
	wrongSecret := []byte("wrong-jwt-secret")

	claims := Claims{
		UserID:   1,
		Username: "user",
		Role:     RoleAdmin,
		Type:     "access",
		IssuedAt: time.Now().Unix(),
		Expires:  time.Now().Add(15 * time.Minute).Unix(),
	}

	token, err := signToken(claims, wrongSecret)
	if err != nil {
		t.Fatalf("signing token: %v", err)
	}

	_, err = ValidateToken(token, secret)
	if err == nil {
		t.Fatal("expected error for wrong signature")
	}
	if !strings.Contains(err.Error(), "invalid token signature") {
		t.Fatalf("expected signature error, got %q", err.Error())
	}
}

func TestJWTMalformedToken(t *testing.T) {
	_, err := ValidateToken("not.a.valid.jwt.token", []byte("secret"))
	if err == nil {
		t.Fatal("expected error for malformed token")
	}

	_, err = ValidateToken("onlyonepart", []byte("secret"))
	if err == nil {
		t.Fatal("expected error for single part")
	}
}

func TestPasswordHashAndVerify(t *testing.T) {
	password := "mySecurePassword123"
	hash, err := hashPassword(password)
	if err != nil {
		t.Fatalf("hashing password: %v", err)
	}
	if hash == password {
		t.Fatal("hash should not equal plaintext")
	}
	if !checkPassword(password, hash) {
		t.Fatal("correct password should verify")
	}
	if checkPassword("wrongPassword", hash) {
		t.Fatal("wrong password should not verify")
	}
}

func TestRoleAccess(t *testing.T) {
	tests := []struct {
		name    string
		path    string
		role    string
		wantErr bool
	}{
		{name: "admin can access settlements", path: "/api/v1/settlements", role: RoleAdmin, wantErr: false},
		{name: "admin can access anything", path: "/api/v1/fraud/alerts", role: RoleAdmin, wantErr: false},
		{name: "agent can access cards", path: "/api/v1/cards", role: RoleAgent, wantErr: false},
		{name: "agent cannot access settlements", path: "/api/v1/settlements", role: RoleAgent, wantErr: true},
		{name: "merchant can access merchants", path: "/api/v1/merchants/1", role: RoleMerchant, wantErr: false},
		{name: "merchant cannot access fraud", path: "/api/v1/fraud/alerts", role: RoleMerchant, wantErr: true},
		{name: "system can access sync", path: "/api/v1/sync", role: RoleSystem, wantErr: false},
		{name: "system cannot access settlements", path: "/api/v1/settlements", role: RoleSystem, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := checkRoleAccess(tt.path, tt.role)
			if tt.wantErr && err == nil {
				t.Fatal("expected access denied, got nil")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("expected access granted, got %v", err)
			}
		})
	}
}

func TestAuthMiddleware_PublicPaths(t *testing.T) {
	secret := []byte("test-secret!")
	handler := Middleware(secret)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	paths := []string{"/health", "/ready", "/metrics", "/api/v1/auth/login", "/api/v1/auth/refresh"}
	for _, p := range paths {
		t.Run(p, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, p, nil)
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, req)
			if w.Code != http.StatusOK {
				t.Fatalf("expected 200 for public path %s, got %d", p, w.Code)
			}
		})
	}
}

func TestAuthMiddleware_MissingToken(t *testing.T) {
	secret := []byte("test-secret!")
	handler := Middleware(secret)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/merchants", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}

func TestAuthMiddleware_ValidToken(t *testing.T) {
	secret := []byte("test-secret!")

	claims := Claims{
		UserID: 1, Username: "admin", Role: RoleAdmin, Type: "access",
		IssuedAt: time.Now().Unix(), Expires: time.Now().Add(15 * time.Minute).Unix(),
	}
	token, _ := signToken(claims, secret)

	handler := Middleware(secret)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c := GetClaims(r.Context())
		if c == nil {
			t.Fatal("claims should be in context")
		}
		if c.Username != "admin" {
			t.Fatalf("expected admin, got %s", c.Username)
		}
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/merchants", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

func TestAuthMiddleware_ExpiredToken(t *testing.T) {
	secret := []byte("test-secret!")

	claims := Claims{
		UserID: 1, Username: "admin", Role: RoleAdmin, Type: "access",
		IssuedAt: time.Now().Add(-2 * time.Hour).Unix(),
		Expires:  time.Now().Add(-1 * time.Hour).Unix(),
	}
	token, _ := signToken(claims, secret)

	handler := Middleware(secret)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/merchants", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}

func TestAuthMiddleware_RoleEnforcement(t *testing.T) {
	secret := []byte("test-secret!")

	claims := Claims{
		UserID: 2, Username: "agent1", Role: RoleAgent, Type: "access",
		IssuedAt: time.Now().Unix(), Expires: time.Now().Add(15 * time.Minute).Unix(),
	}
	token, _ := signToken(claims, secret)

	handler := Middleware(secret)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/settlements/calculate", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for agent accessing settlements, got %d", w.Code)
	}
}

func TestAuthMiddleware_RefreshTokenRejectedForAPI(t *testing.T) {
	secret := []byte("test-secret!")

	claims := Claims{
		UserID: 1, Username: "admin", Role: RoleAdmin, Type: "refresh",
		IssuedAt: time.Now().Unix(), Expires: time.Now().Add(7 * 24 * time.Hour).Unix(),
	}
	token, _ := signToken(claims, secret)

	handler := Middleware(secret)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/merchants", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for refresh token used as access, got %d", w.Code)
	}
}

func TestConstants(t *testing.T) {
	if RoleAdmin != "admin" {
		t.Fatalf("expected admin, got %s", RoleAdmin)
	}
	if RoleAgent != "agent" {
		t.Fatalf("expected agent, got %s", RoleAgent)
	}
	if RoleMerchant != "merchant" {
		t.Fatalf("expected merchant, got %s", RoleMerchant)
	}
	if RoleSystem != "system" {
		t.Fatalf("expected system, got %s", RoleSystem)
	}
	if AccessTokenDuration != 15*time.Minute {
		t.Fatalf("expected 15min, got %v", AccessTokenDuration)
	}
	if RefreshTokenDuration != 7*24*time.Hour {
		t.Fatalf("expected 7d, got %v", RefreshTokenDuration)
	}
}

func TestExtractBearerToken(t *testing.T) {
	tests := []struct {
		name   string
		header string
		want   string
	}{
		{name: "valid bearer", header: "Bearer abc123", want: "abc123"},
		{name: "case insensitive", header: "bearer abc123", want: "abc123"},
		{name: "empty", header: "", want: ""},
		{name: "no bearer prefix", header: "Basic abc", want: ""},
		{name: "bearer only", header: "Bearer ", want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			if tt.header != "" {
				r.Header.Set("Authorization", tt.header)
			}
			got := extractBearerToken(r)
			if got != tt.want {
				t.Fatalf("expected %q, got %q", tt.want, got)
			}
		})
	}
}
