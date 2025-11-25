package middleware

import (
	"log"

	"github.com/gin-gonic/gin"
	uuid "github.com/google/uuid"
)

const xRequestId = "X-Request-Id"

// RequestIDMiddleware ...
// Generate a unique ID and attach it to each request for future reference or use
func RequestMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		uuid := uuid.New()
		log.Printf("Start processing request. ID: %s", uuid.String())
		ctx.Writer.Header().Set(xRequestId, uuid.String())

		ctx.Next()
	}
}
