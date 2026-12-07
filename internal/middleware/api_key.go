package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func APIKeyAuth(apiKey string) gin.HandlerFunc {

	return func(c *gin.Context) {

		requestKey := c.GetHeader("X-API-Key")

		if apiKey == "" || requestKey != apiKey {

			c.JSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"message": "Unauthorized access",
			})

			c.Abort()
			return
		}

		c.Next()
	}
}