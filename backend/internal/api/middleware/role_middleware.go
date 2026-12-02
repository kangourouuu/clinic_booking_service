package middleware

import (
	"net/http"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"
)

var clinicalStaffRoles = []string{"doctor", "nurse"}

func RequireRole(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		_, role, err := GetUserInfoFromContext(c)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authentication required."})
			c.Abort()
			return
		}

		if !slices.Contains(roles, role) {
			c.JSON(http.StatusForbidden, gin.H{"error": "Insufficient permissions."})
			c.Abort()
			return
		}

		c.Next()
	}
}

func CanAccessPatientData(c *gin.Context, patientID string) bool {
	userID, role, err := GetUserInfoFromContext(c)
	if err != nil {
		return false
	}
	if slices.Contains(clinicalStaffRoles, role) {
		return true
	}
	return role == "patient" && patientID != "" && strings.EqualFold(userID, patientID)
}
