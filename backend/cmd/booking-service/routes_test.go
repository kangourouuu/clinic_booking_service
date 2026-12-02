package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
)

const bookingTestSecret = "booking-test-secret"

func tokenFor(t *testing.T, sub, role string) string {
	t.Helper()
	claims := jwt.MapClaims{"sub": sub, "role": role, "exp": float64(time.Now().Add(time.Hour).Unix())}
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(bookingTestSecret))
	assert.NoError(t, err)
	return signed
}

func bookingRouterForRejectionTests() http.Handler {
	return newRouter(bookingHandlers{}, newWebSocketUpgrader(), newHub(), newHub())
}

func send(t *testing.T, method, path, bearer string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, nil)
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	bookingRouterForRejectionTests().ServeHTTP(w, req)
	return w
}

func TestBookingHistoryRejectsSpoofedGatewayHeader(t *testing.T) {
	t.Setenv("SECRET_KEY", bookingTestSecret)
	w := send(t, http.MethodGet, "/api/v1/bookings/history?patient_id=victim", "", map[string]string{
		"X-User-ID": "victim-uuid",
	})
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestBookingCreateRequiresAuthentication(t *testing.T) {
	t.Setenv("SECRET_KEY", bookingTestSecret)
	w := send(t, http.MethodPost, "/api/v1/bookings", "", nil)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestMarkCompleteRejectsPatient(t *testing.T) {
	t.Setenv("SECRET_KEY", bookingTestSecret)
	w := send(t, http.MethodDelete, "/api/nurse/mark_complete?queueId=1", tokenFor(t, "patient-1", "patient"), nil)
	assert.Equal(t, http.StatusForbidden, w.Code)
}

func TestMarkCompleteRejectsUnauthenticated(t *testing.T) {
	t.Setenv("SECRET_KEY", bookingTestSecret)
	w := send(t, http.MethodDelete, "/api/v1/queues/1/complete", "", nil)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestNurseQueueSocketRejectsDoctorToken(t *testing.T) {
	t.Setenv("SECRET_KEY", bookingTestSecret)
	w := send(t, http.MethodGet, "/api/nurse/queues", tokenFor(t, "doctor-1", "doctor"), nil)
	assert.Equal(t, http.StatusForbidden, w.Code)
}

func TestDoctorQueueSocketRequiresAuthentication(t *testing.T) {
	t.Setenv("SECRET_KEY", bookingTestSecret)
	w := send(t, http.MethodGet, "/api/doctor/queues", "", nil)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

var patientOnlyRoutes = map[string]string{
	"create booking":     "/api/v1/bookings",
	"reopen booking":     "/api/v1/bookings/abc/reopen",
	"register a service": "/api/patient/register-service/7c9e6679-7425-40de-944b-e07fc1f90ae7",
}

func TestBookingCreateAndReopenRejectNonPatientRoles(t *testing.T) {
	t.Setenv("SECRET_KEY", bookingTestSecret)
	for name, path := range patientOnlyRoutes {
		for _, role := range []string{"doctor", "nurse", "admin"} {
			t.Run(name+" as "+role, func(t *testing.T) {
				w := send(t, http.MethodPost, path, tokenFor(t, "3f2b8c1e-5d4a-4b6e-9a7f-1c2d3e4f5a6b", role), nil)
				assert.Equal(t, http.StatusForbidden, w.Code)
			})
		}
	}
}

func TestBookingCreateAndReopenReachHandlerForPatient(t *testing.T) {
	t.Setenv("SECRET_KEY", bookingTestSecret)
	for name, path := range patientOnlyRoutes {
		t.Run(name, func(t *testing.T) {
			w := send(t, http.MethodPost, path, tokenFor(t, "3f2b8c1e-5d4a-4b6e-9a7f-1c2d3e4f5a6b", "patient"), nil)
			assert.Equal(t, http.StatusBadRequest, w.Code)
		})
	}
}
