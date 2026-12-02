package api

import (
	"backend/internal/infrastructure/db"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/uptrace/bun/driver/pgdriver"
)

const routesTestSecret = "routes-test-secret"

type unreachableDatabase struct {
	db.DatabaseConnection
	bunDB *bun.DB
}

func (u unreachableDatabase) GetDB() *bun.DB { return u.bunDB }

func monolithRouter(t *testing.T) http.Handler {
	t.Helper()
	t.Setenv("SECRET_KEY", routesTestSecret)
	dsn := "postgres://nobody:nothing@127.0.0.1:1/none?sslmode=disable"
	bunDB := bun.NewDB(sql.OpenDB(pgdriver.NewConnector(pgdriver.WithDSN(dsn), pgdriver.WithDialTimeout(200*time.Millisecond))), pgdialect.New())
	previous := db.DatabaseClient
	db.DatabaseClient = unreachableDatabase{bunDB: bunDB}
	t.Cleanup(func() {
		db.DatabaseClient = previous
		_ = bunDB.Close()
	})
	gin.SetMode(gin.TestMode)
	r := gin.New()
	SetupRoutes(r.Group("/"), nil, nil, nil, nil)
	return r
}

func monolithToken(t *testing.T, sub, role string) string {
	t.Helper()
	claims := jwt.MapClaims{"sub": sub, "role": role, "exp": float64(time.Now().Add(time.Hour).Unix())}
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(routesTestSecret))
	assert.NoError(t, err)
	return signed
}

func monolithStatus(r http.Handler, method, path, token string) int {
	req := httptest.NewRequest(method, path, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w.Code
}

func TestMonolithAdminRoutesRequireAdminRole(t *testing.T) {
	r := monolithRouter(t)
	routes := []struct{ method, path string }{
		{http.MethodGet, "/admin/patients"},
		{http.MethodPost, "/admin/create-doctor"},
		{http.MethodPost, "/admin/create-service"},
		{http.MethodDelete, "/admin/patient/p-1"},
		{http.MethodDelete, "/admin/doctor/d-1"},
	}
	for _, rt := range routes {
		t.Run(rt.method+" "+rt.path, func(t *testing.T) {
			assert.Equal(t, http.StatusUnauthorized, monolithStatus(r, rt.method, rt.path, ""))
			for _, role := range []string{"patient", "doctor", "nurse"} {
				assert.Equal(t, http.StatusForbidden, monolithStatus(r, rt.method, rt.path, monolithToken(t, "u-1", role)), role)
			}
		})
	}
}

func TestMonolithProfileUpdateRejectsNonOwners(t *testing.T) {
	r := monolithRouter(t)
	const ownerID = "3f2b8c1e-5d4a-4b6e-9a7f-1c2d3e4f5a6b"
	cases := []struct {
		name, path, sub, role string
	}{
		{"other patient", "/patient/" + ownerID, "9a1d2e3f-4b5c-4d6e-8f70-112233445566", "patient"},
		{"doctor on patient", "/patient/" + ownerID, "doc-1", "doctor"},
		{"nurse on patient", "/patient/" + ownerID, "nurse-1", "nurse"},
		{"patient on doctor", "/doctor/" + ownerID, ownerID, "patient"},
		{"other doctor", "/doctor/" + ownerID, "doc-2", "doctor"},
		{"other nurse", "/nurse/" + ownerID, "nurse-2", "nurse"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, http.StatusForbidden, monolithStatus(r, http.MethodPut, tc.path, monolithToken(t, tc.sub, tc.role)))
		})
	}
}
