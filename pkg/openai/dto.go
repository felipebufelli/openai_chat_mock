package openai

// ChatCompletionRequest representa o payload da requisição POST /v1/chat/completions.
type ChatCompletionRequest struct {
	Model          string    `json:"model"`
	ConversationID string    `json:"conversation_id,omitempty"`
	Messages       []Message `json:"messages"`
}

// Message representa uma mensagem no contrato da API.
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ChatCompletionResponse representa o payload da resposta no formato OpenAI.
type ChatCompletionResponse struct {
	ID               string   `json:"id"`
	Object           string   `json:"object"`
	ConversationID   string   `json:"conversation_id,omitempty"`
	Choices          []Choice `json:"choices"`
}

// Choice representa uma escolha na resposta.
type Choice struct {
	Index   int     `json:"index"`
	Message Message `json:"message"`
}
