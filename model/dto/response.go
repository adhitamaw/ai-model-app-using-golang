package dto

type Translation struct {
	TranslationText string `json:"translation_text"`
}

type Chat struct {
	GeneratedText string `json:"generated_text"`
}

type ChatCompletionResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

type Error struct {
	Error         string  `json:"error"`
	EstimatedTime float32 `json:"estimated_time"`
}
