package repository

import (
	"context"

	"backend/internal/domain"
)

// ConversationRepository define a interface de persistência de conversas e mensagens.
type ConversationRepository interface {
	GetByID(ctx context.Context, id string) (*domain.Conversation, error)
	SaveConversation(ctx context.Context, c *domain.Conversation) error
	SaveMessage(ctx context.Context, m *domain.Message) error
	ListMessagesByConversationID(ctx context.Context, conversationID string) ([]*domain.Message, error)
}
