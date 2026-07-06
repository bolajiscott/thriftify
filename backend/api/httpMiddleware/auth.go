package httpmiddleware

import (
	"strings"
	"thriftify/utils"

	"github.com/gin-gonic/gin"
)

func AuthorizeRequest(jwtSecret string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		// Get the Authorization header from the request
		authHeader := ctx.GetHeader("Authorization")
		if authHeader == "" {
			ctx.AbortWithStatusJSON(401, gin.H{"error": "Authorization header is required"})
			return
		}

		// Split the header to get the token
		tokenParts := strings.Split(authHeader, " ")
		if len(tokenParts) != 2 || tokenParts[0] != "Bearer" {
			ctx.AbortWithStatusJSON(401, gin.H{"error": "Invalid Authorization header format"})
			return
		}

		tokenString := tokenParts[1]

		// Validate the token (you can implement your own validation logic)
		payload, err := utils.ValidateJWTToken(tokenString, jwtSecret)
		if err != nil {
			ctx.AbortWithStatusJSON(401, gin.H{"error": "Invalid or expired token"})
			return
		}

		// Store the payload in the context for further use
		ctx.Set("user", payload)

		// Continue to the next handler
		ctx.Next()
	}
}
