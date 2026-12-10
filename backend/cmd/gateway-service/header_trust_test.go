package main

import (
	"backend/pkg/constants"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
)

const gatewayTestSecret = "gateway-test-secret"

func init() {
	gin.SetMode(gin.TestMode)
}

func echoIdentityRouter() *gin.Engine {
	r := gin.New()
	r.Use(tracingAndAuthMiddleware())
	r.GET("/x", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"user_id":   c.Request.Header.Get(constants.HeaderUserID),
			"user_role": c.Request.Header.Get(constants.HeaderUserRole),
		})
	})
	return r
}

func performIdentityRequest(t *testing.T, bearer string, headers map[string]string) string {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	echoIdentityRouter().ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	return w.Body.String()
}

func signGatewayToken(t *testing.T, claims jwt.MapClaims) string {
	t.Helper()
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(gatewayTestSecret))
	assert.NoError(t, err)
	return signed
}

func TestGatewayStripsSpoofedIdentityHeadersWithoutToken(t *testing.T) {
	t.Setenv("SECRET_KEY", gatewayTestSecret)
	body := performIdentityRequest(t, "", map[string]string{
		constants.HeaderUserID:   "11111111-1111-1111-1111-111111111111",
		constants.HeaderUserRole: "admin",
	})
	assert.JSONEq(t, `{"user_id":"","user_role":""}`, body)
}

func TestGatewayStripsSpoofedIdentityHeadersWithInvalidToken(t *testing.T) {
	t.Setenv("SECRET_KEY", gatewayTestSecret)
	body := performIdentityRequest(t, "not-a-jwt", map[string]string{
		constants.HeaderUserID:   "11111111-1111-1111-1111-111111111111",
		constants.HeaderUserRole: "admin",
	})
	assert.JSONEq(t, `{"user_id":"","user_role":""}`, body)
}

func TestGatewayOverwritesSpoofedHeadersWithVerifiedClaims(t *testing.T) {
	t.Setenv("SECRET_KEY", gatewayTestSecret)
	token := signGatewayToken(t, jwt.MapClaims{
		"sub":  "patient-42",
		"role": "patient",
		"exp":  float64(time.Now().Add(time.Hour).Unix()),
	})
	body := performIdentityRequest(t, token, map[string]string{
		constants.HeaderUserID:   "11111111-1111-1111-1111-111111111111",
		constants.HeaderUserRole: "admin",
	})
	assert.JSONEq(t, `{"user_id":"patient-42","user_role":"patient"}`, body)
}
