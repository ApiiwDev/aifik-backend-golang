package controllers

import (
	"net/http"

	"aifik-backend-golang/config"
	"aifik-backend-golang/models"

	"github.com/gin-gonic/gin"
)

func GetAIConfigs(c *gin.Context) {
	rows, err := config.DB.Query("SELECT id, api_key, model, is_active, email, updated_at FROM ai_config")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var results []models.AIConfig

	for rows.Next() {
		var d models.AIConfig
		if err := rows.Scan(&d.ID, &d.APIKey, &d.Model, &d.IsActive, &d.Email, &d.UpdatedAt); err != nil {
			continue
		}
		results = append(results, d)
	}

	c.JSON(http.StatusOK, gin.H{"data": results})
}
