package main

import (
	"log"
	"net/http"
	"os"

	apphttp "backend/internal/http"
	"backend/internal/http/handlers"
	"backend/internal/infra/db"
	"backend/internal/repository/sqlite"
	"backend/internal/service"
)

func main() {
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "./data/chat.db"
	}

	database, err := db.OpenSQLite(dbPath)
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}
	defer database.Close()

	convRepo := sqlite.NewConversationRepository(database)
	chatSvc := service.NewChatService(convRepo)
	chatHandler := handlers.NewChatHandler(chatSvc)

	r := apphttp.SetupRoutes(chatHandler)
	addr := ":8080"
	if p := os.Getenv("PORT"); p != "" {
		addr = ":" + p
	}

	log.Printf("server listening on %s", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
