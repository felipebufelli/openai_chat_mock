package http

import (
	stdhttp "net/http"

	"backend/internal/http/handlers"
)

// SetupRoutes configura as rotas do servidor.
func SetupRoutes(chatHandler *handlers.ChatHandler) stdhttp.Handler {
	mux := stdhttp.NewServeMux()
	mux.HandleFunc("/v1/chat/completions", chatHandler.ChatCompletions)
	return mux
}
