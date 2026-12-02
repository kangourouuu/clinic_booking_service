package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
)

func putProfile(t *testing.T, ownerRole, token, targetID string) int {
	t.Helper()
	r := gin.New()
	r.PUT("/:id", AuthMiddleware(), RequireOwnerOrAdmin(ownerRole), okHandler)
	req := httptest.NewRequest(http.MethodPut, "/"+targetID, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w.Code
}

func TestRequireOwnerOrAdminProfileUpdateRules(t *testing.T) {
	t.Setenv("SECRET_KEY", testSecret)
	const target = "AAAAAAAA-1111-1111-1111-111111111111"
	cases := []struct {
		name      string
		ownerRole string
		role      string
		sub       string
		want      int
	}{
		{"owner patient allowed, case-insensitive", "patient", "patient", "aaaaaaaa-1111-1111-1111-111111111111", http.StatusOK},
		{"other patient denied", "patient", "patient", "bbbbbbbb-2222-2222-2222-222222222222", http.StatusForbidden},
		{"doctor cannot change patient", "patient", "doctor", "doc-1", http.StatusForbidden},
		{"nurse cannot change patient", "patient", "nurse", "nurse-1", http.StatusForbidden},
		{"admin may change patient", "patient", "admin", "admin-1", http.StatusOK},
		{"owner doctor allowed", "doctor", "doctor", target, http.StatusOK},
		{"other doctor denied", "doctor", "doctor", "doc-2", http.StatusForbidden},
		{"patient with doctor id on doctor route denied", "doctor", "patient", target, http.StatusForbidden},
		{"owner nurse allowed", "nurse", "nurse", target, http.StatusOK},
		{"patient cannot change nurse sharing id", "nurse", "patient", target, http.StatusForbidden},
		{"admin may change nurse", "nurse", "admin", "admin-1", http.StatusOK},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			token := signToken(t, testSecret, validClaims(tc.sub, tc.role))
			assert.Equal(t, tc.want, putProfile(t, tc.ownerRole, token, target))
		})
	}
}

func TestRequireOwnerOrAdminWithoutClaimsIsUnauthorized(t *testing.T) {
	r := gin.New()
	r.PUT("/:id", RequireOwnerOrAdmin("patient"), okHandler)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPut, "/x", nil))
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestValidateTokenWithoutExpIsRejectedNotPanicking(t *testing.T) {
	t.Setenv("SECRET_KEY", testSecret)
	token := signToken(t, testSecret, jwt.MapClaims{"sub": "p-1", "role": "admin"})
	w := serve(t, okHandler, []gin.HandlerFunc{AuthMiddleware()}, token, nil)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestValidateTokenWithNonNumericExpIsRejected(t *testing.T) {
	t.Setenv("SECRET_KEY", testSecret)
	token := signToken(t, testSecret, jwt.MapClaims{"sub": "p-1", "role": "admin", "exp": "never"})
	w := serve(t, okHandler, []gin.HandlerFunc{AuthMiddleware()}, token, nil)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}
