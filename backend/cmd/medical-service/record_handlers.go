package main

import (
	"backend/internal/api/middleware"
	"backend/internal/domain/patient"
	"backend/pkg/app_response/response"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"github.com/uptrace/bun"
)

type createExamRequest struct {
	PatientID     string  `json:"patient_id"`
	DoctorID      string  `json:"doctor_id"`
	QueueID       int     `json:"queue_id"`
	BloodPressure string  `json:"blood_pressure"`
	HeartRate     int     `json:"heart_rate"`
	Temperature   float64 `json:"temperature"`
	OxygenLevel   float64 `json:"oxygen_level"`
	Weight        float64 `json:"weight"`
	Height        float64 `json:"height"`
	Diagnosis     string  `json:"diagnosis"`
	ClinicalNotes string  `json:"clinical_notes"`
}

func createExamHandler(dbClient *bun.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req createExamRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid exam request: " + err.Error()})
			return
		}

		patientUUID, err := uuid.Parse(req.PatientID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid patient UUID"})
			return
		}

		var bmi float64
		if req.Height > 0 && req.Weight > 0 {
			heightMeters := req.Height
			if heightMeters > 3.0 {
				heightMeters = heightMeters / 100.0
			}
			bmi = req.Weight / (heightMeters * heightMeters)
		}

		exam := &patient.GeneralExamination{
			GeneralExamID: uuid.New(),
			PatientId:     patientUUID,
			VitalSigns:    req.BloodPressure,
			Temperature:   req.Temperature,
			Weight:        req.Weight,
			Height:        req.Height,
			BMI:           bmi,
		}

		if _, err := dbClient.NewInsert().Model(exam).Exec(c.Request.Context()); err != nil {
			logrus.Errorf("Failed to record examination: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save examination: " + err.Error()})
			return
		}

		c.JSON(http.StatusCreated, response.NewCustomSuccessResponse(http.StatusCreated, gin.H{
			"exam_id":     exam.GeneralExamID,
			"patient_id":  exam.PatientId,
			"bmi":         bmi,
			"vital_signs": exam.VitalSigns,
		}, "Clinical examination recorded"))
	}
}

func getRecordsHandler(dbClient *bun.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		patientIDStr := c.Param("patientId")
		patientUUID, err := uuid.Parse(patientIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid patient UUID"})
			return
		}

		if !middleware.CanAccessPatientData(c, patientUUID.String()) {
			c.JSON(http.StatusForbidden, gin.H{"error": "Insufficient permissions."})
			return
		}

		var exams []*patient.GeneralExamination
		_ = dbClient.NewSelect().
			Model(&exams).
			Where("patient_id = ?", patientUUID).
			Scan(c.Request.Context())

		var histories []*patient.MedicalHistory
		_ = dbClient.NewSelect().
			Model(&histories).
			Where("patient_id = ?", patientUUID).
			Scan(c.Request.Context())

		c.JSON(http.StatusOK, response.NewCustomSuccessResponse(http.StatusOK, gin.H{
			"patient_id":        patientUUID,
			"examinations":      exams,
			"medical_histories": histories,
		}, "Medical records fetched"))
	}
}
