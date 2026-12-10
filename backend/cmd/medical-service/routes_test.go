package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
)

const medicalTestSecret = "medical-test-secret"

func init() {
	gin.SetMode(gin.TestMode)
}

func medicalToken(t *testing.T, sub, role string) string {
	t.Helper()
	claims := jwt.MapClaims{"sub": sub, "role": role, "exp": float64(time.Now().Add(time.Hour).Unix())}
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(medicalTestSecret))
	assert.NoError(t, err)
	return signed
}

func medicalRequest(t *testing.T, method, path, bearer, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	w := httptest.NewRecorder()
	newRouter(nil, nil, nil).ServeHTTP(w, req)
	return w
}

func TestRecordsRejectUnauthenticated(t *testing.T) {
	t.Setenv("SECRET_KEY", medicalTestSecret)
	w := medicalRequest(t, http.MethodGet, "/api/v1/medical/records/11111111-1111-1111-1111-111111111111", "", "")
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestRecordsRejectOtherPatient(t *testing.T) {
	t.Setenv("SECRET_KEY", medicalTestSecret)
	w := medicalRequest(t, http.MethodGet, "/api/v1/medical/records/11111111-1111-1111-1111-111111111111",
		medicalToken(t, "22222222-2222-2222-2222-222222222222", "patient"), "")
	assert.Equal(t, http.StatusForbidden, w.Code)
}

func TestPrescriptionLookupRejectsUnauthenticated(t *testing.T) {
	t.Setenv("SECRET_KEY", medicalTestSecret)
	w := medicalRequest(t, http.MethodGet, "/api/v1/prescriptions/1", "", "")
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestPrescriptionCreateRejectsPatient(t *testing.T) {
	t.Setenv("SECRET_KEY", medicalTestSecret)
	w := medicalRequest(t, http.MethodPost, "/api/v1/prescriptions",
		medicalToken(t, "11111111-1111-1111-1111-111111111111", "patient"), `{"queue_id":1,"drug_name":"x"}`)
	assert.Equal(t, http.StatusForbidden, w.Code)
}

func TestExaminationCreateRejectsNurse(t *testing.T) {
	t.Setenv("SECRET_KEY", medicalTestSecret)
	w := medicalRequest(t, http.MethodPost, "/api/v1/medical/examinations",
		medicalToken(t, "nurse-1", "nurse"), `{"patient_id":"11111111-1111-1111-1111-111111111111"}`)
	assert.Equal(t, http.StatusForbidden, w.Code)
}

func TestExaminationCreateRejectsUnauthenticated(t *testing.T) {
	t.Setenv("SECRET_KEY", medicalTestSecret)
	w := medicalRequest(t, http.MethodPost, "/api/v1/medical/examinations", "", `{}`)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}
