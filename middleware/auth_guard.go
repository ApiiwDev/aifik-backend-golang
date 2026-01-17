package middleware

import (
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

func AuthGuard() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("Authorization")

		validToken := os.Getenv("AUTHORIZED_TOKEN")

		if validToken == "" {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Server Misconfiguration: Token not set"})
			c.Abort()
			return
		}

		if token != validToken {
			c.JSON(http.StatusUnauthorized, gin.H{"message": "Token Invalid", "system_token": validToken})
			c.Abort()
			return
		}

		c.Next()
	}
}