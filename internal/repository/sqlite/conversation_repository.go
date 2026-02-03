package sqlite

import (
	"context"
	"database/sql"

	"backend/internal/domain"
)

// ConversationRepository implementa repository.ConversationRepository com SQLite.
type ConversationRepository struct {
	db *sql.DB
}

// NewConversationRepository cria um novo repositório.
func NewConversationRepository(db *sql.DB) *ConversationRepository {
	return &ConversationRepository{db: db}
}

// GetByID retorna uma conversa pelo ID.
func (r *ConversationRepository) GetByID(ctx context.Context, id string) (*domain.Conversation, error) {
	var c domain.Conversation
	err := r.db.QueryRowContext(ctx,
		`SELECT id, model, created_at, updated_at FROM conversations WHERE id = ?`,
		id,
	).Scan(&c.ID, &c.Model, &c.CreatedAt, &c.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}

// SaveConversation persiste uma conversa.
func (r *ConversationRepository) SaveConversation(ctx context.Context, c *domain.Conversation) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT OR REPLACE INTO conversations (id, model, created_at, updated_at) VALUES (?, ?, ?, ?)`,
		c.ID, c.Model, c.CreatedAt, c.UpdatedAt,
	)
	return err
}

// SaveMessage persiste uma mensagem.
func (r *ConversationRepository) SaveMessage(ctx context.Context, m *domain.Message) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO messages (id, conversation_id, role, content, created_at) VALUES (?, ?, ?, ?, ?)`,
		m.ID, m.ConversationID, m.Role, m.Content, m.CreatedAt,
	)
	return err
}

// ListMessagesByConversationID retorna todas as mensagens de uma conversa, ordenadas por created_at.
func (r *ConversationRepository) ListMessagesByConversationID(ctx context.Context, conversationID string) ([]*domain.Message, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, conversation_id, role, content, created_at FROM messages WHERE conversation_id = ? ORDER BY created_at ASC`,
		conversationID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*domain.Message
	for rows.Next() {
		var m domain.Message
		if err := rows.Scan(&m.ID, &m.ConversationID, &m.Role, &m.Content, &m.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, &m)
	}
	return list, rows.Err()
}
