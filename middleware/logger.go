package middleware

import (
	"fmt"
	"net/http"
	"time"

	"aifik-backend-golang/pkg/logger"

	"github.com/gin-gonic/gin"
)

func RequestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery

		c.Next()

		end := time.Now()
		latency := end.Sub(start)

		logger.Log.WithFields(map[string]interface{}{
			"context": "HTTP",
			"method":  c.Request.Method,
			"path":    path,
			"query":   query,
			"status":  c.Writer.Status(),
			"latency": latency.String(),
			"ip":      c.ClientIP(),
		}).Infof("%s %s %d %s", c.Request.Method, path, c.Writer.Status(), latency)
	}
}

func GlobalErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				logger.Error("ExceptionFilter", "Internal Server Error", fmt.Errorf("%v", err))
				
				c.JSON(http.StatusInternalServerError, gin.H{
					"statusCode": 500,
					"message":    "Internal Server Error",
					"timestamp":  time.Now().Format(time.RFC3339),
				})
				c.Abort()
			}
		}()
		c.Next()
	}
}