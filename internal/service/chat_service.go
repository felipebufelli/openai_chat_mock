package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"backend/internal/domain"
	"backend/internal/repository"
	"backend/pkg/openai"

	"github.com/google/uuid"
)

var ErrNoMessages = errors.New("messages list is required and cannot be empty")

// ChatService concentra a lógica de negócio do chat (histórico + resposta simulada).
type ChatService struct {
	repo repository.ConversationRepository
}

// NewChatService cria um novo ChatService.
func NewChatService(repo repository.ConversationRepository) *ChatService {
	return &ChatService{repo: repo}
}

// ChatCompletions processa a requisição, persiste mensagens e retorna uma resposta simulada.
func (s *ChatService) ChatCompletions(ctx context.Context, req *openai.ChatCompletionRequest) (*openai.ChatCompletionResponse, error) {
	if len(req.Messages) == 0 {
		return nil, ErrNoMessages
	}

	now := time.Now().UnixMilli()
	conversationID := req.ConversationID
	if conversationID == "" {
		conversationID = "conv-" + uuid.New().String()
	}

	// Carrega ou cria conversa
	conv, err := s.repo.GetByID(ctx, conversationID)
	if err != nil {
		return nil, err
	}
	if conv == nil {
		conv = &domain.Conversation{
			ID:        conversationID,
			Model:     req.Model,
			CreatedAt: now,
			UpdatedAt: now,
		}
		if err := s.repo.SaveConversation(ctx, conv); err != nil {
			return nil, err
		}
	} else {
		conv.UpdatedAt = now
		if err := s.repo.SaveConversation(ctx, conv); err != nil {
			return nil, err
		}
	}

	// Persiste apenas as novas mensagens do usuário (última do request)
	for i, msg := range req.Messages {
		if msg.Role != "user" && msg.Role != "assistant" {
			continue
		}
		dm := &domain.Message{
			ID:             "msg-" + uuid.New().String(),
			ConversationID: conversationID,
			Role:           msg.Role,
			Content:        msg.Content,
			CreatedAt:      now + int64(i),
		}
		if err := s.repo.SaveMessage(ctx, dm); err != nil {
			return nil, err
		}
	}

	// Histórico para contexto da resposta simulada
	history, err := s.repo.ListMessagesByConversationID(ctx, conversationID)
	if err != nil {
		return nil, err
	}

	lastUserContent := ""
	for i := len(req.Messages) - 1; i >= 0; i-- {
		if req.Messages[i].Role == "user" {
			lastUserContent = req.Messages[i].Content
			break
		}
	}
	if lastUserContent == "" && len(req.Messages) > 0 {
		lastUserContent = req.Messages[len(req.Messages)-1].Content
	}

	content := s.mockResponse(lastUserContent, history)

	// Persiste a resposta do assistant
	assistantMsg := &domain.Message{
		ID:             "msg-" + uuid.New().String(),
		ConversationID: conversationID,
		Role:           "assistant",
		Content:        content,
		CreatedAt:      time.Now().UnixMilli(),
	}
	if err := s.repo.SaveMessage(ctx, assistantMsg); err != nil {
		return nil, err
	}

	return &openai.ChatCompletionResponse{
		ID:             "chatcmpl-" + uuid.New().String()[:8],
		Object:         "chat.completion",
		ConversationID: conversationID,
		Choices: []openai.Choice{
			{
				Index: 0,
				Message: openai.Message{
					Role:    "assistant",
					Content: content,
				},
			},
		},
	}, nil
}

// mockResponse gera uma resposta simulada com base na última mensagem e no histórico.
// Não utiliza IA real nem chamadas externas.
func (s *ChatService) mockResponse(lastUserContent string, history []*domain.Message) string {
	lower := strings.ToLower(strings.TrimSpace(lastUserContent))
	switch {
	case lower == "":
		return "Não recebi nenhuma mensagem. Como posso ajudar?"
	case strings.Contains(lower, "olá") || strings.Contains(lower, "oi") || strings.Contains(lower, "ola"):
		return "Olá! Sou um assistente simulado. Como posso ajudar você hoje?"
	case strings.Contains(lower, "obrigad"):
		return "Por nada! Fico feliz em ajudar. Se precisar de mais alguma coisa, é só dizer."
	case strings.Contains(lower, "tchau") || strings.Contains(lower, "até logo"):
		return "Até logo! Foi um prazer conversar."
	case strings.Contains(lower, "histórico") || strings.Contains(lower, "historico"):
		count := 0
		for _, m := range history {
			if m.Role == "user" || m.Role == "assistant" {
				count++
			}
		}
		return fmt.Sprintf("Nesta conversa há %d mensagens no histórico. Esta resposta foi gerada com base no contexto simulado.", count)
	default:
		return fmt.Sprintf("Resposta simulada para: \"%s\". (Mock: nenhuma IA real utilizada.)", lastUserContent)
	}
}
