package server

import (
	"log"
	"net/http"

	"github.com/Acad600-TPA/WEB-VM-242/services/chat-service/config"
	"github.com/Acad600-TPA/WEB-VM-242/services/chat-service/internal/handler"
	"github.com/gorilla/mux"
)

func StartWebSocketServer(wsManager *handler.WebSocketManager) {
	router := mux.NewRouter()

	router.HandleFunc("/ws/chat", wsManager.HandleWebSocket)

	router.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("WebSocket server is running"))
	})

	log.Printf("WebSocket server listening on port %s", config.WebSocketPort)
	if err := http.ListenAndServe(":"+config.WebSocketPort, router); err != nil {
		log.Fatalf("Failed to start WebSocket server: %v", err)
	}
}
