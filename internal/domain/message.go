package domain

// Message representa uma mensagem no domínio, sem dependências de serialização.
type Message struct {
	ID             string
	ConversationID string
	Role           string // "user" ou "assistant"
	Content        string
	CreatedAt      int64
}
