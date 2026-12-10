package main

import (
	"backend/internal/api/middleware"
	"backend/internal/domain/dto/dtodoctor"
	"backend/internal/domain/patient"
	doctorusecase "backend/internal/usecase/doctor_usecase"
	serviceusecase "backend/internal/usecase/service_usecase"
	"backend/pkg/app_response/response"
	"backend/pkg/constants"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/uptrace/bun"
)

func createReceiptHandler(doctorUsecase doctorusecase.DoctorUsecase, bookingUsecase serviceusecase.BookingQueueUseCase) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req dtodoctor.CreateDrugReceiptRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
			return
		}

		if req.DrugReceiptId == uuid.Nil {
			req.DrugReceiptId = uuid.New()
		}

		if err := doctorUsecase.CreateDrugReceipt(c.Request.Context(), &req); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create prescription: " + err.Error()})
			return
		}

		if req.QueueId > 0 {
			_ = bookingUsecase.UpdateBookingStatus(c.Request.Context(), req.QueueId, constants.BookingStatusCompleted)
		}

		c.JSON(http.StatusCreated, response.NewCustomSuccessResponse(http.StatusCreated, gin.H{
			"prescription_id": req.DrugReceiptId,
			"queue_id":        req.QueueId,
			"drug_name":       req.DrugName,
			"instructions":    req.UsageInstructions,
		}, "Digital prescription created successfully"))
	}
}

func prescriptionOwnerID(receipt *patient.DrugReceipt) string {
	if receipt.BookingQueue == nil {
		return ""
	}
	return receipt.BookingQueue.PatientId.String()
}

func getPrescriptionHandler(dbClient *bun.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		receipt := &patient.DrugReceipt{}
		query := dbClient.NewSelect().Model(receipt).Relation("BookingQueue")

		if receiptUUID, err := uuid.Parse(idStr); err == nil {
			query = query.Where("drug_receipt_id = ?", receiptUUID)
		} else if queueID, convErr := strconv.Atoi(idStr); convErr == nil {
			query = query.Where("queue_id = ?", queueID)
		} else {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID format"})
			return
		}

		if err := query.Scan(c.Request.Context()); err != nil || !middleware.CanAccessPatientData(c, prescriptionOwnerID(receipt)) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Prescription not found"})
			return
		}

		c.JSON(http.StatusOK, response.NewCustomSuccessResponse(http.StatusOK, receipt, "Prescription fetched"))
	}
}
