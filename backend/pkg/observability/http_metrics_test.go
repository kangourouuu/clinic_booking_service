package observability

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/testutil"
	"github.com/stretchr/testify/assert"
)

func newInstrumentedRouter(service string) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	Instrument(r, service)
	r.GET("/api/v1/bookings/:id", func(c *gin.Context) { c.String(http.StatusOK, "ok") })
	r.POST("/api/v1/bookings", func(c *gin.Context) { c.Status(http.StatusConflict) })
	return r
}

func serve(r *gin.Engine, method, path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(method, path, nil))
	return rec
}

func counter(service, method, route, status string) float64 {
	return testutil.ToFloat64(httpRequestsTotal.WithLabelValues(service, method, route, status))
}

func TestRouteLabelUsesPatternNotRawPath(t *testing.T) {
	r := newInstrumentedRouter("test-pattern")

	serve(r, http.MethodGet, "/api/v1/bookings/101")
	serve(r, http.MethodGet, "/api/v1/bookings/202")

	assert.Equal(t, 2.0, counter("test-pattern", "GET", "/api/v1/bookings/:id", "200"))
	assert.Equal(t, 0.0, counter("test-pattern", "GET", "/api/v1/bookings/101", "200"))
}

func TestStatusIsRecorded(t *testing.T) {
	r := newInstrumentedRouter("test-status")

	serve(r, http.MethodPost, "/api/v1/bookings")

	assert.Equal(t, 1.0, counter("test-status", "POST", "/api/v1/bookings", "409"))
	assert.Equal(t, 0.0, counter("test-status", "POST", "/api/v1/bookings", "200"))
}

func TestUnmatchedPathsShareOneLabel(t *testing.T) {
	r := newInstrumentedRouter("test-unmatched")

	serve(r, http.MethodGet, "/nope/1")
	serve(r, http.MethodGet, "/nope/2")

	assert.Equal(t, 2.0, counter("test-unmatched", "GET", "unmatched", "404"))
}

func TestMetricsEndpointIsPublicAndExposesSeries(t *testing.T) {
	r := newInstrumentedRouter("test-endpoint")
	serve(r, http.MethodGet, "/api/v1/bookings/7")

	rec := serve(r, http.MethodGet, "/metrics")

	assert.Equal(t, http.StatusOK, rec.Code)
	body := rec.Body.String()
	assert.True(t, strings.Contains(body, `http_requests_total{method="GET",route="/api/v1/bookings/:id",service="test-endpoint",status="200"} 1`))
	assert.False(t, strings.Contains(body, "/api/v1/bookings/7"))
}
