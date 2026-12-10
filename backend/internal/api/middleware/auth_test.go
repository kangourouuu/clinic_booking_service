package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
)

const testSecret = "test-secret-key"

func init() {
	gin.SetMode(gin.TestMode)
}

func signToken(t *testing.T, secret string, claims jwt.MapClaims) string {
	t.Helper()
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
	assert.NoError(t, err)
	return signed
}

func validClaims(sub, role string) jwt.MapClaims {
	return jwt.MapClaims{"sub": sub, "role": role, "exp": float64(time.Now().Add(time.Hour).Unix())}
}

func serve(t *testing.T, route gin.HandlerFunc, middlewares []gin.HandlerFunc, bearer string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	r := gin.New()
	r.GET("/x", append(middlewares, route)...)
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func okHandler(c *gin.Context) {
	c.Status(http.StatusOK)
}

func TestAuthMiddlewareRejectsSpoofedGatewayHeadersWithoutToken(t *testing.T) {
	t.Setenv("SECRET_KEY", testSecret)
	w := serve(t, okHandler, []gin.HandlerFunc{AuthMiddleware()}, "", map[string]string{
		"X-User-ID":   "11111111-1111-1111-1111-111111111111",
		"X-User-Role": "admin",
	})
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestAuthMiddlewareRejectsSpoofedHeadersWithInvalidToken(t *testing.T) {
	t.Setenv("SECRET_KEY", testSecret)
	w := serve(t, okHandler, []gin.HandlerFunc{AuthMiddleware()}, "garbage", map[string]string{
		"X-User-ID":   "11111111-1111-1111-1111-111111111111",
		"X-User-Role": "admin",
	})
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestAuthMiddlewareAcceptsValidToken(t *testing.T) {
	t.Setenv("SECRET_KEY", testSecret)
	token := signToken(t, testSecret, validClaims("patient-1", "patient"))
	w := serve(t, okHandler, []gin.HandlerFunc{AuthMiddleware()}, token, nil)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestAuthMiddlewareRejectsExpiredToken(t *testing.T) {
	t.Setenv("SECRET_KEY", testSecret)
	claims := validClaims("patient-1", "patient")
	claims["exp"] = float64(time.Now().Add(-time.Minute).Unix())
	w := serve(t, okHandler, []gin.HandlerFunc{AuthMiddleware()}, signToken(t, testSecret, claims), nil)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestAuthMiddlewareRejectsTokenSignedWithOtherKey(t *testing.T) {
	t.Setenv("SECRET_KEY", testSecret)
	token := signToken(t, "attacker-key", validClaims("patient-1", "admin"))
	w := serve(t, okHandler, []gin.HandlerFunc{AuthMiddleware()}, token, nil)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestAuthMiddlewareRejectsEverythingWhenSecretUnset(t *testing.T) {
	t.Setenv("SECRET_KEY", "")
	token := signToken(t, "", validClaims("patient-1", "admin"))
	w := serve(t, okHandler, []gin.HandlerFunc{AuthMiddleware()}, token, nil)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestRequireRoleRejectsWrongRole(t *testing.T) {
	t.Setenv("SECRET_KEY", testSecret)
	token := signToken(t, testSecret, validClaims("patient-1", "patient"))
	w := serve(t, okHandler, []gin.HandlerFunc{AuthMiddleware(), RequireRole("admin")}, token, nil)
	assert.Equal(t, http.StatusForbidden, w.Code)
}

func TestRequireRoleAllowsListedRole(t *testing.T) {
	t.Setenv("SECRET_KEY", testSecret)
	token := signToken(t, testSecret, validClaims("admin-1", "admin"))
	w := serve(t, okHandler, []gin.HandlerFunc{AuthMiddleware(), RequireRole("nurse", "admin")}, token, nil)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestRequireRoleWithNoRolesDeniesAuthenticatedUser(t *testing.T) {
	t.Setenv("SECRET_KEY", testSecret)
	token := signToken(t, testSecret, validClaims("admin-1", "admin"))
	w := serve(t, okHandler, []gin.HandlerFunc{AuthMiddleware(), RequireRole()}, token, nil)
	assert.Equal(t, http.StatusForbidden, w.Code)
}

func TestRequireRoleRejectsMissingClaims(t *testing.T) {
	w := serve(t, okHandler, []gin.HandlerFunc{RequireRole("admin")}, "", nil)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func accessCheckHandler(target string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if CanAccessPatientData(c, target) {
			c.Status(http.StatusOK)
			return
		}
		c.Status(http.StatusForbidden)
	}
}

func TestCanAccessPatientDataRules(t *testing.T) {
	t.Setenv("SECRET_KEY", testSecret)
	const owner = "AAAAAAAA-1111-1111-1111-111111111111"
	cases := []struct {
		name   string
		role   string
		sub    string
		target string
		want   int
	}{
		{"owner patient allowed, case-insensitive", "patient", "aaaaaaaa-1111-1111-1111-111111111111", owner, http.StatusOK},
		{"other patient denied", "patient", "bbbbbbbb-2222-2222-2222-222222222222", owner, http.StatusForbidden},
		{"patient with empty target denied", "patient", "", "", http.StatusForbidden},
		{"doctor reads any patient", "doctor", "doc-1", owner, http.StatusOK},
		{"nurse reads any patient", "nurse", "nurse-1", owner, http.StatusOK},
		{"admin is not clinical staff", "admin", "admin-1", owner, http.StatusForbidden},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			token := signToken(t, testSecret, validClaims(tc.sub, tc.role))
			w := serve(t, accessCheckHandler(tc.target), []gin.HandlerFunc{AuthMiddleware()}, token, nil)
			assert.Equal(t, tc.want, w.Code)
		})
	}
}
