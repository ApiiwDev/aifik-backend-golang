package services

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"strings"
	"time"

	"aifik-backend-golang/config"
	"aifik-backend-golang/models"

	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

func GenerateGeminiResponse(topic string, contextData string, userQuestion string) (string, error) {

	rows, err := config.DB.Query("SELECT id, api_key, model, email FROM ai_config WHERE is_active = true")
	if err != nil {
		return "", fmt.Errorf("gagal mengambil konfigurasi AI: %v", err)
	}
	defer rows.Close()

	var activeConfigs []models.AIConfig

	for rows.Next() {
		var c models.AIConfig
		
		if err := rows.Scan(&c.ID, &c.APIKey, &c.Model, &c.Email); err != nil {
			log.Println("Error scanning config:", err)
			continue
		}
		activeConfigs = append(activeConfigs, c)
	}

	if len(activeConfigs) == 0 {
		log.Println("❌ Tidak ada API Key Gemini yang aktif di database!")
		return "", fmt.Errorf("AI Configuration missing")
	}

	rand.Seed(time.Now().UnixNano())
	randomIndex := rand.Intn(len(activeConfigs))
	selectedConfig := activeConfigs[randomIndex]

	emailStr := "unknown"
	if selectedConfig.Email != nil {
		emailStr = *selectedConfig.Email
	}
	log.Printf("🤖 Using API Key from email: %s (Model: %s)", emailStr, selectedConfig.Model)

	role := "Asisten Umum"
	contextName := "umum"

	switch topic {
	case "hr_and_finance":
		role = "Staf Ahli HR dan Keuangan"
		contextName = "Sumber Daya Manusia dan Keuangan"
	case "laboratory":
		role = "Koordinator Laboratorium"
		contextName = "Laboratorium"
	case "academic_service":
		role = "Staf Layanan Akademik"
		contextName = "Layanan Akademik"
	}

	if contextData == "" {
		contextData = "Tidak ada data spesifik ditemukan."
	}

	prompt := fmt.Sprintf(`
		[INSTRUKSI SISTEM]
		Anda adalah %s di Fakultas Industri Kreatif (FIK).
		Lingkup kerja anda HANYA seputar bidang: %s.

		[ATURAN UTAMA]
		1. Validasi Relevansi Topik (PENTING):
			- Jika pertanyaan user TIDAK berhubungan dengan %s (misalnya: bertanya soal alat lab/laboran padahal anda di Layanan Akademik, atau bertanya gaji saat anda di Laboratorium), JANGAN DIJAWAB.
			- Langsung berikan respon baku: "Pertanyaan tersebut diluar konteks %s."

		2. Penggunaan Data:
			- Jika topiknya sudah sesuai, jawablah BERDASARKAN [DATA PENGETAHUAN] dibawah.
			- Jika jawaban tidak ada di data. katakan: "Mohon maaf, informasi tersebut belum tersedia."

		3. Larangan:
			- Jangan mengarang jawaban di luar data.
			- Jangan menjawab pernyaan lintas divisi meskipun anda tahu jawabannya secara umum.

		[DATA PENGETAHUAN DARI DATABASE]
		%s

		[PERTANYAAN USER]
		%s

		[JAWABAN ANDA]
	`, role, contextName, contextName, contextName, contextData, userQuestion)

	ctx := context.Background()
	client, err := genai.NewClient(ctx, option.WithAPIKey(selectedConfig.APIKey))
	if err != nil {
		return "", err
	}
	defer client.Close()

	model := client.GenerativeModel(selectedConfig.Model)
	
	resp, err := model.GenerateContent(ctx, genai.Text(prompt))
	if err != nil {
		log.Printf("❌ Gemini Error [Email: %s]: %v", emailStr, err)

		errMsg := strings.ToLower(err.Error())
		if strings.Contains(errMsg, "429") || strings.Contains(errMsg, "quota") || strings.Contains(errMsg, "resourceexhausted") {
			log.Printf("⚠️ Quota Exceeded for ID: %d. Disabling Key...", selectedConfig.ID)
			
			_, dbErr := config.DB.Exec("UPDATE ai_config SET is_active = false WHERE id = ?", selectedConfig.ID)
			if dbErr != nil {
				log.Printf("Failed to disable key ID %d: %v", selectedConfig.ID, dbErr)
			}
		}

		return "", fmt.Errorf("maaf, sedang ada gangguan pada layanan AI")
	}

	if len(resp.Candidates) > 0 && len(resp.Candidates[0].Content.Parts) > 0 {
		return fmt.Sprintf("%s", resp.Candidates[0].Content.Parts[0]), nil
	}

	return "Maaf, AI tidak dapat menghasilkan jawaban.", nil
}