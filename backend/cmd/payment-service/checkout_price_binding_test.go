package main

import (
	"backend/internal/domain/examination/service"
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stripe/stripe-go/v82"

	persistence "backend/internal/infrastructure/persistence/service_repository"
)

const cheapServiceID = "11111111-2222-4333-8444-555555555555"

type catalogServiceRepo struct {
	persistence.ServiceRepository
	services map[uuid.UUID]*service.Services
}

func (c catalogServiceRepo) GetServiceByServiceId(_ context.Context, id uuid.UUID) (*service.Services, error) {
	svc, ok := c.services[id]
	if !ok {
		return nil, sql.ErrNoRows
	}
	return svc, nil
}

func priceCatalog(expensiveCost, cheapCost float64) catalogServiceRepo {
	return catalogServiceRepo{services: map[uuid.UUID]*service.Services{
		uuid.MustParse(checkoutServiceID): {ServiceName: "Kham chuyen khoa", ServiceCode: "SPEC", Cost: expensiveCost},
		uuid.MustParse(cheapServiceID):    {ServiceName: "Kham co ban", ServiceCode: "BASIC", Cost: cheapCost},
	}}
}

func postCheckoutWithCatalog(t *testing.T, catalog catalogServiceRepo, lookup *fakeBookingQueueLookup, sessions *recordingSessions, body string) *httptest.ResponseRecorder {
	t.Helper()
	t.Setenv("SECRET_KEY", paymentTestSecret)
	withStripeKey(t, "sk_test_placeholder")
	h := newRouter(paymentHandlers{
		webhookSecret: webhookTestSecret,
		bookingLookup: lookup,
		deadlines:     lookup,
		serviceRepo:   catalog,
		createSession: sessions.create,
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/payments/checkout", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+paymentToken(t, checkoutOwnerID, "patient"))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

func chargedAmount(t *testing.T, params *stripe.CheckoutSessionParams) int64 {
	t.Helper()
	require.Len(t, params.LineItems, 1)
	return stripe.Int64Value(params.LineItems[0].PriceData.UnitAmount)
}

func TestCheckoutRejectsServiceIdThatDiffersFromBooking(t *testing.T) {
	lookup := openPendingBooking()
	sessions := &recordingSessions{}
	body := `{"booking_queue_id":42,"service_id":"` + cheapServiceID + `"}`

	w := postCheckoutWithCatalog(t, priceCatalog(500000, 1000), lookup, sessions, body)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Empty(t, sessions.params, "no Stripe session may be created for a mismatched service")
	assert.Nil(t, lookup.rows[checkoutQueueID].PaymentDeadline, "a rejected request must not claim the payment deadline")
}

func TestCheckoutChargesBookedServicePriceWhenBodyOmitsServiceId(t *testing.T) {
	sessions := &recordingSessions{}

	w := postCheckoutWithCatalog(t, priceCatalog(500000, 1000), openPendingBooking(), sessions, `{"booking_queue_id":42}`)

	require.Equal(t, http.StatusOK, w.Code)
	require.Len(t, sessions.params, 1)
	assert.Equal(t, int64(500000), chargedAmount(t, sessions.params[0]))
	assert.Equal(t, checkoutServiceID, sessions.params[0].Metadata["service_id"])
	assert.Equal(t, "Kham chuyen khoa", sessions.params[0].Metadata["service_name"])
}

func TestCheckoutAcceptsMatchingServiceIdCaseInsensitively(t *testing.T) {
	sessions := &recordingSessions{}
	body := `{"booking_queue_id":42,"service_id":"` + strings.ToUpper(checkoutServiceID) + `"}`

	w := postCheckoutWithCatalog(t, priceCatalog(500000, 1000), openPendingBooking(), sessions, body)

	require.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, int64(500000), chargedAmount(t, sessions.params[0]))
}

func TestCheckoutRaisesChargeToMinimumForCheapBookedService(t *testing.T) {
	sessions := &recordingSessions{}

	w := postCheckoutWithCatalog(t, priceCatalog(500, 1000), openPendingBooking(), sessions, `{"booking_queue_id":42}`)

	require.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, int64(1000), chargedAmount(t, sessions.params[0]))
}

func TestCheckoutBookingWithMalformedServiceIdIsServerError(t *testing.T) {
	lookup := openPendingBooking()
	lookup.rows[checkoutQueueID].ServiceId = "not-a-uuid"
	sessions := &recordingSessions{}

	w := postCheckoutWithCatalog(t, priceCatalog(500000, 1000), lookup, sessions, `{"booking_queue_id":42}`)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Empty(t, sessions.params)
}

func TestCheckoutBookedServiceMissingFromCatalogIsNotFound(t *testing.T) {
	sessions := &recordingSessions{}

	w := postCheckoutWithCatalog(t, catalogServiceRepo{services: nil}, openPendingBooking(), sessions, `{"booking_queue_id":42}`)

	assert.Equal(t, http.StatusNotFound, w.Code)
	assert.Empty(t, sessions.params)
}

func TestCheckoutMetadataComesFromBookingNotRequestBody(t *testing.T) {
	sessions := &recordingSessions{}
	body := `{"booking_queue_id":42,"patient_name":"","patient_email":"evil@example.com","patient_phone":"1","appointment_date":"not-a-date"}`

	w := postCheckoutWithCatalog(t, priceCatalog(500000, 1000), openPendingBooking(), sessions, body)

	require.Equal(t, http.StatusOK, w.Code)
	metadata := sessions.params[0].Metadata
	assert.Equal(t, "Nguyen Van A", metadata["patient_name"])
	assert.Equal(t, "a@example.com", metadata["patient_email"])
	assert.Equal(t, "0900000000", metadata["patient_phone_number"])
	assert.Equal(t, "2027-01-15T08:30:00Z", metadata["appointment_date"])
	assert.Equal(t, checkoutOwnerID, metadata["patient_id"])
}
