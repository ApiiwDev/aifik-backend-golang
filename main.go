package main

import (
	"fmt"
	"os"
	"time"

	"aifik-backend-golang/config"
	"aifik-backend-golang/controllers"
	"aifik-backend-golang/middleware"
	"aifik-backend-golang/pkg/logger"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {

	godotenv.Load()

	logger.Init()
	logger.Info("Bootstrap", "Logger initialized successfully 🚀")

	config.ConnectDB()
	config.InitCache()

	r := gin.New()

	r.SetTrustedProxies(nil)

	r.Use(middleware.RequestLogger())

	r.Use(gin.CustomRecovery(func(c *gin.Context, recovered interface{}) {
		if err, ok := recovered.(error); ok {
			logger.Error("GlobalFilter", "Panic Recovered", err)
		} else {
			logger.Error("GlobalFilter", "Panic Recovered", fmt.Errorf("%v", recovered))
		}
		c.AbortWithStatusJSON(500, gin.H{"message": "Internal Server Error"})
	}))

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	r.POST("/chat", middleware.AuthGuard(), controllers.CreateChat)

	port := os.Getenv("PORT")

	logger.Info("Bootstrap", fmt.Sprintf("Server running on http://localhost:%s", port))

	fmt.Printf("🚀 Server berjalan di http://localhost%s\n", port)

	if err := r.Run(":" + port); err != nil {
		logger.Error("Bootstrap", "Failed to start server", err)
	}
}
