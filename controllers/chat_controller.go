package controllers

import (
	"net/http"

	"aifik-backend-golang/models"
	"aifik-backend-golang/services"

	"github.com/gin-gonic/gin"
)

func CreateChat(c *gin.Context) {
	var dto models.CreateChatDto

	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Data", "details": err.Error()})
		return
	}

	response, err := services.ProcessChat(dto)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}
