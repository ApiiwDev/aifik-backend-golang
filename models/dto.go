package models

type CreateChatDto struct {
	Question QuestionDto `json:"question"`
}

type QuestionDto struct {
	Selection string `json:"selection"`
	Text      string `json:"text"`
}

type ChatResponse struct {
	Status int         `json:"status"`
	Data   ChatData    `json:"data"`
}

type ChatData struct {
	Topic     string `json:"topic"`
	Question  string `json:"question"`
	Text      string `json:"text"`
	Timestamp string `json:"timestamp"`
}