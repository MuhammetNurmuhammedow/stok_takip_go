package middleware

import (
	"crypto/rand"
	"crypto/rsa"
	"net/http"
	"net/http/httptest"
	"testing"

	"stok_takip_go/internal/config"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func TestAuthMiddleware(t *testing.T) {
	cfg := &config.Config{
		JWTSecret: "test-secret-key-with-sufficient-length",
		JWTExpiry: 1,
	}

	app := fiber.New()
	app.Get("/protected", AuthMiddleware(cfg), func(c *fiber.Ctx) error {
		return c.SendStatus(fiber.StatusOK)
	})

	// 1. Missing header -> 401
	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test error: %v", err)
	}
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 for missing header, got %d", resp.StatusCode)
	}

	// 2. Valid HMAC token -> 200
	uid := primitive.NewObjectID().Hex()
	tid := primitive.NewObjectID().Hex()
	validToken, err := GenerateToken(cfg, uid, tid, "store_admin", "tester")
	if err != nil {
		t.Fatalf("GenerateToken error: %v", err)
	}
	req = httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+validToken)
	resp, err = app.Test(req)
	if err != nil {
		t.Fatalf("app.Test error: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 for valid token, got %d", resp.StatusCode)
	}

	// 3. Wrong secret -> 401
	wrongCfg := &config.Config{JWTSecret: "different-secret", JWTExpiry: 1}
	wrongToken, _ := GenerateToken(wrongCfg, uid, tid, "store_admin", "tester")
	req = httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+wrongToken)
	resp, _ = app.Test(req)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 for wrong secret, got %d", resp.StatusCode)
	}

	// 4. Unexpected signing algorithm (RS256) -> 401
	privKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("rsa.GenerateKey error: %v", err)
	}
	rsaTok := jwt.NewWithClaims(jwt.SigningMethodRS256, JWTClaims{UserID: uid, TenantID: tid, Role: "store_admin"})
	rsaStr, err := rsaTok.SignedString(privKey)
	if err != nil {
		t.Fatalf("rsa sign error: %v", err)
	}
	req = httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+rsaStr)
	resp, _ = app.Test(req)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 for RS256 token, got %d", resp.StatusCode)
	}
}

func TestRequireRoleAndTenant(t *testing.T) {
	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error {
		if r := c.Get("X-Test-Role"); r != "" {
			c.Locals("role", r)
		}
		if tid := c.Get("X-Test-Tenant"); tid != "" {
			c.Locals("tenant_id", tid)
		}
		return c.Next()
	})
	app.Get("/store", RequireTenant(), RequireRole("store_admin", "seller"), func(c *fiber.Ctx) error {
		return c.SendStatus(fiber.StatusOK)
	})

	validTenant := primitive.NewObjectID().Hex()

	cases := []struct {
		name   string
		role   string
		tenant string
		want   int
	}{
		{"valid_store_admin", "store_admin", validTenant, http.StatusOK},
		{"empty_tenant", "store_admin", "", http.StatusForbidden},
		{"invalid_tenant_hex", "store_admin", "not-an-objectid", http.StatusForbidden},
		{"zero_tenant_oid", "store_admin", primitive.NilObjectID.Hex(), http.StatusForbidden},
		{"disallowed_role", "customer", validTenant, http.StatusForbidden},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/store", nil)
			if tc.role != "" {
				req.Header.Set("X-Test-Role", tc.role)
			}
			if tc.tenant != "" {
				req.Header.Set("X-Test-Tenant", tc.tenant)
			}
			resp, err := app.Test(req)
			if err != nil {
				t.Fatalf("app.Test error: %v", err)
			}
			if resp.StatusCode != tc.want {
				t.Fatalf("got status %d, want %d", resp.StatusCode, tc.want)
			}
		})
	}
}
