package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func corsTestRouter(handlerCalled *bool) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(AllowCORS())
	r.GET("/x", func(c *gin.Context) {
		*handlerCalled = true
		c.Status(http.StatusOK)
	})
	return r
}

func serveCORS(t *testing.T, r *gin.Engine, method, origin string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, "/x", nil)
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestAllowCORSEchoesListedOrigin(t *testing.T) {
	called := false
	w := serveCORS(t, corsTestRouter(&called), http.MethodGet, "http://localhost:3000")

	assert.Equal(t, "http://localhost:3000", w.Header().Get("Access-Control-Allow-Origin"))
	assert.Equal(t, "true", w.Header().Get("Access-Control-Allow-Credentials"))
	assert.True(t, called)
}

func TestAllowCORSAcceptsFrontendURLFromEnv(t *testing.T) {
	t.Setenv("FRONTEND_URL", "https://app.example.test")
	called := false
	w := serveCORS(t, corsTestRouter(&called), http.MethodGet, "https://app.example.test")

	assert.Equal(t, "https://app.example.test", w.Header().Get("Access-Control-Allow-Origin"))
}

func TestAllowCORSRejectsUnlistedAndLookalikeOrigins(t *testing.T) {
	for _, origin := range []string{"https://evil.example", "http://localhost:3000.evil.example", "http://localhost:3001"} {
		called := false
		w := serveCORS(t, corsTestRouter(&called), http.MethodGet, origin)

		assert.Empty(t, w.Header().Get("Access-Control-Allow-Origin"), origin)
		assert.Empty(t, w.Header().Get("Access-Control-Allow-Credentials"), origin)
		assert.True(t, called, "non-preflight request still reaches the handler: %s", origin)
	}
}

func TestAllowCORSPreflightEndsWithNoContent(t *testing.T) {
	called := false
	w := serveCORS(t, corsTestRouter(&called), http.MethodOptions, "http://localhost:5173")

	assert.Equal(t, http.StatusNoContent, w.Code)
	assert.Equal(t, "http://localhost:5173", w.Header().Get("Access-Control-Allow-Origin"))
	assert.False(t, called)
}

func TestAllowCORSWithoutOriginUsesLocalDevDefault(t *testing.T) {
	called := false
	w := serveCORS(t, corsTestRouter(&called), http.MethodGet, "")

	assert.Equal(t, localDevOrigin, w.Header().Get("Access-Control-Allow-Origin"))
	assert.True(t, called)
}
