package services

import (
	"fmt"
	"log"
	"regexp"
	"strings"
	"time"

	"aifik-backend-golang/config"
	"aifik-backend-golang/models"

	"github.com/patrickmn/go-cache"
)

var nonAlphanumericRegex = regexp.MustCompile(`[^a-zA-Z0-9]+`)

func ProcessChat(dto models.CreateChatDto) (models.ChatResponse, error) {
	selection := dto.Question.Selection
	text := dto.Question.Text

	cacheKey := fmt.Sprintf("chat:%s:%s", selection, strings.ToLower(strings.TrimSpace(text)))

	if val, found := config.AppCache.Get(cacheKey); found {
		log.Println("Serving from Memory Cache!")

		cachedResponse := val.(string)

		return models.ChatResponse{
			Status: 200,
			Data: models.ChatData{
				Topic:     selection,
				Question:  text,
				Text:      cachedResponse,
				Timestamp: time.Now().Format(time.RFC3339),
			},
		}, nil
	}

	rawWords := strings.Fields(text)
	var keywords []string
	for _, w := range rawWords {
		clean := nonAlphanumericRegex.ReplaceAllString(w, "")
		if len(clean) > 3 {
			keywords = append(keywords, clean)
		}
	}

	query := "SELECT description FROM knowledge_base WHERE topic = ?"
	args := []interface{}{selection}

	if len(keywords) > 0 {
		query += " AND ("
		var orConditions []string
		for _, kw := range keywords {
			orConditions = append(orConditions, "keyword LIKE ?")
			args = append(args, "%"+kw+"%")
		}
		query += strings.Join(orConditions, " OR ") + ")"
	}

	rows, err := config.DB.Query(query, args...)
	if err != nil {
		return models.ChatResponse{}, err
	}
	defer rows.Close()

	var contextList []string
	for rows.Next() {
		var desc string
		if err := rows.Scan(&desc); err == nil {
			contextList = append(contextList, desc)
		}
	}

	if len(contextList) == 0 {
		log.Println("[FALLBACK TRIGGERED]")
		rowsFallback, err := config.DB.Query("SELECT description FROM knowledge_base WHERE topic = ? ORDER BY id DESC LIMIT 20", selection)
		if err == nil {
			defer rowsFallback.Close()
			for rowsFallback.Next() {
				var desc string
				if err := rowsFallback.Scan(&desc); err == nil {
					contextList = append(contextList, desc)
				}
			}
		}
	}

	contextString := "- " + strings.Join(contextList, "\n- ")

	aiResponseText, err := GenerateGeminiResponse(selection, contextString, text)
	if err != nil {
		log.Println("Error Gemini:", err)
		aiResponseText = "Maaf, terjadi kesalahan pada AI service."
	}

	config.AppCache.Set(cacheKey, aiResponseText, cache.DefaultExpiration)

	return models.ChatResponse{
		Status: 200,
		Data: models.ChatData{
			Topic:     selection,
			Question:  text,
			Text:      aiResponseText,
			Timestamp: time.Now().Format(time.RFC3339),
		},
	}, nil
}