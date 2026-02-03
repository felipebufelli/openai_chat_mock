package handlers

import (
	"encoding/json"
	"net/http"

	"backend/internal/service"
	"backend/pkg/openai"
)

// ChatHandler lida com requisições de chat completions.
type ChatHandler struct {
	chatService *service.ChatService
}

// NewChatHandler cria um novo ChatHandler.
func NewChatHandler(chatService *service.ChatService) *ChatHandler {
	return &ChatHandler{chatService: chatService}
}

// ChatCompletions processa POST /v1/chat/completions.
func (h *ChatHandler) ChatCompletions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req openai.ChatCompletionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}

	if len(req.Messages) == 0 {
		http.Error(w, "messages is required and cannot be empty", http.StatusBadRequest)
		return
	}

	if req.Model == "" {
		req.Model = "gpt-4o-mini"
	}

	resp, err := h.chatService.ChatCompletions(r.Context(), &req)
	if err != nil {
		if err == service.ErrNoMessages {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(resp)
}
