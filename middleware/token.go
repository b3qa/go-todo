package middleware

import (
	"errors"
	"fmt"
	"net/http"
	"todo-api/services"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
)

var authService = new(services.AuthService)

// TokenAuthMiddleware ...
// JWT Authentication middleware attached to each request that needs to be authenitcated to validate the access_token in the header
func TokenMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		userId, err := authService.GetCurrentUserID(ctx.Request)
		if err != nil {
			var ve *jwt.ValidationError
			if errors.As(err, &ve) {
				if ve.Errors&jwt.ValidationErrorExpired != 0 {
					ctx.Writer.Header().Set("token-expired", "true")
				}
			}

			ctx.Writer.Header().Set("www-authenticate", fmt.Sprintf("Bearer token error: %s", err.Error()))

			ctx.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		ctx.Set("userID", userId)
		ctx.Next()
	}
}
