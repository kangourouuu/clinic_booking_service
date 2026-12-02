package main

import (
	"backend/internal/api/middleware"
	"backend/pkg/app_response/response"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"github.com/stripe/stripe-go/v82"
	"github.com/stripe/stripe-go/v82/checkout/session"
)

type checkoutRequest struct {
	BookingQueueID  int    `json:"booking_queue_id"`
	ServiceID       string `json:"service_id"`
	PatientName     string `json:"patient_name"`
	PatientEmail    string `json:"patient_email"`
	PatientPhone    string `json:"patient_phone"`
	AppointmentDate string `json:"appointment_date"`
}

type checkoutSessionCreator func(params *stripe.CheckoutSessionParams) (*stripe.CheckoutSession, error)

func createStripeCheckoutSession(params *stripe.CheckoutSessionParams) (*stripe.CheckoutSession, error) {
	return session.New(params)
}

func (h paymentHandlers) checkout(c *gin.Context) {
	var req checkoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid checkout request: " + err.Error()})
		return
	}

	patientID, _, err := middleware.GetUserInfoFromContext(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Authentication required."})
		return
	}

	if req.BookingQueueID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "booking_queue_id is required"})
		return
	}

	if stripe.Key == "" {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Stripe API key is not configured"})
		return
	}

	serviceID, err := uuid.Parse(req.ServiceID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid service ID"})
		return
	}

	if err := verifyCheckoutBooking(c.Request.Context(), h.bookingLookup, patientID, req.BookingQueueID); err != nil {
		status, message := checkoutBookingRejection(err)
		c.JSON(status, gin.H{"error": message})
		return
	}

	service, err := h.serviceRepo.GetServiceByServiceId(c.Request.Context(), serviceID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Service not found"})
		return
	}

	amount := service.Cost
	if amount < 1000 {
		amount = 1000
	}

	deadline, claimed, err := h.paymentDeadlineFor(c.Request.Context(), req.BookingQueueID, time.Now())
	if err != nil {
		status, message := checkoutBookingRejection(err)
		c.JSON(status, gin.H{"error": message})
		return
	}

	frontendURL := os.Getenv("FRONTEND_URL")
	if frontendURL == "" {
		frontendURL = "http://localhost:8080"
	}

	params := &stripe.CheckoutSessionParams{
		Mode: stripe.String(string(stripe.CheckoutSessionModePayment)),
		LineItems: []*stripe.CheckoutSessionLineItemParams{
			{
				PriceData: &stripe.CheckoutSessionLineItemPriceDataParams{
					Currency: stripe.String(string(stripe.CurrencyVND)),
					ProductData: &stripe.CheckoutSessionLineItemPriceDataProductDataParams{
						Name:        stripe.String(service.ServiceName),
						Description: stripe.String("Clinic medical consultation & service"),
					},
					UnitAmount: stripe.Int64(int64(amount)),
				},
				Quantity: stripe.Int64(1),
			},
		},
		SuccessURL: stripe.String(fmt.Sprintf("%s/payment/success?session_id={CHECKOUT_SESSION_ID}", frontendURL)),
		CancelURL:  stripe.String(fmt.Sprintf("%s/payment/cancel", frontendURL)),
		ExpiresAt:  stripe.Int64(deadline.Unix()),
		Metadata: map[string]string{
			"booking_queue_id":     strconv.Itoa(req.BookingQueueID),
			"patient_id":           patientID,
			"patient_name":         req.PatientName,
			"patient_email":        req.PatientEmail,
			"patient_phone_number": req.PatientPhone,
			"service_id":           serviceID.String(),
			"service_name":         service.ServiceName,
			"service_code":         service.ServiceCode,
			"service_cost":         fmt.Sprintf("%.2f", amount),
			"appointment_date":     req.AppointmentDate,
		},
		PaymentMethodTypes: []*string{
			stripe.String("card"),
		},
	}

	params.SetIdempotencyKey(checkoutIdempotencyKey(req.BookingQueueID, deadline))

	s, err := h.createSession(params)
	if err != nil {
		logrus.Errorf("Failed to create Stripe session: %v", err)
		if claimed {
			h.releaseUnusedDeadline(c.Request.Context(), req.BookingQueueID, deadline)
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create checkout session: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, response.NewCustomSuccessResponse(http.StatusOK, gin.H{
		"session_id":   s.ID,
		"checkout_url": s.URL,
	}, "Stripe checkout session created"))
}
