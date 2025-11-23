package middleware

import (
	"github.com/gin-gonic/gin"
	uuid "github.com/google/uuid"
)

// RequestIDMiddleware ...
// Generate a unique ID and attach it to each request for future reference or use
func RequestMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		uuid := uuid.New()
		ctx.Writer.Header().Set("X-Request-Id", uuid.String())
		ctx.Next()
	}
}
