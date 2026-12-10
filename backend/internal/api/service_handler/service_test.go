package servicehandler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestGetServiceByIdRejectsMalformedID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := NewServiceHandler(nil)
	r := gin.New()
	r.GET("/api/v1/catalog/services/:id", h.GetServiceById)

	for _, id := range []string{"not-a-uuid", "123", "00000000-0000-0000-0000-00000000000"} {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/catalog/services/"+id, nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code, id)
		assert.Contains(t, w.Body.String(), "Invalid service ID", id)
	}
}
