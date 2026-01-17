package controllers

import (
	"database/sql"
	"net/http"

	"aifik-backend-golang/config"
	"aifik-backend-golang/models"

	"github.com/gin-gonic/gin"
)

func GetKnowledgeBase(c *gin.Context) {
	topicFilter := c.Query("topic")
	query := "SELECT id, topic, keyword, description, tags, created_at, updated_at FROM knowledge_base"

	var rows *sql.Rows
	var err error

	if topicFilter != "" {
		rows, err = config.DB.Query(query+" WHERE topic = ?", topicFilter)
	} else {
		rows, err = config.DB.Query(query + " LIMIT 100")
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var results []models.KnowledgeBase

	for rows.Next() {
		var k models.KnowledgeBase
		err := rows.Scan(&k.ID, &k.Topic, &k.Keyword, &k.Description, &k.Tags, &k.CreatedAt, &k.UpdatedAt)
		if err != nil {
			continue
		}
		results = append(results, k)
	}

	c.JSON(http.StatusOK, gin.H{"data": results})
}
