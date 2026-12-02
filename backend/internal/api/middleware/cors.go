package middleware

import (
	"net/http"
	"os"
	"slices"

	"github.com/gin-gonic/gin"
)

const localDevOrigin = "http://localhost:3000"

func allowedCORSOrigins() []string {
	origins := []string{localDevOrigin, "http://localhost:5173", "https://clinic-booking-service.vercel.app"}
	if frontendURL := os.Getenv("FRONTEND_URL"); frontendURL != "" {
		origins = append(origins, frontendURL)
	}
	return origins
}

func AllowCORS() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		origin := ctx.Request.Header.Get("Origin")

		switch {
		case origin == "":
			ctx.Writer.Header().Set("Access-Control-Allow-Origin", localDevOrigin)
			setCORSHeaders(ctx)
		case slices.Contains(allowedCORSOrigins(), origin):
			ctx.Writer.Header().Set("Access-Control-Allow-Origin", origin)
			setCORSHeaders(ctx)
		}

		if ctx.Request.Method == http.MethodOptions {
			ctx.AbortWithStatus(http.StatusNoContent)
			return
		}
		ctx.Next()
	}
}

func setCORSHeaders(ctx *gin.Context) {
	ctx.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
	ctx.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, clinic_token, Authorization, Cookie")
	ctx.Writer.Header().Set("Access-Control-Allow-Methods", "POST, GET, PUT, DELETE, OPTIONS, PATCH")
	ctx.Writer.Header().Set("Access-Control-Expose-Headers", "Set-Cookie")
}
