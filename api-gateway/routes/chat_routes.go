package routes

import (
	"github.com/Acad600-TPA/WEB-VM-242/api-gateway/handler"
	"github.com/Acad600-TPA/WEB-VM-242/api-gateway/middleware"
	"github.com/gorilla/mux"
)

func RegisterChatRoutes(router *mux.Router) {
	chatRoutes := router.PathPrefix("/chat").Subrouter()
	chatRoutes.Use(middleware.AuthMiddleware)

	chatRoutes.HandleFunc("", handler.CreateChatHandler).Methods("POST")
	chatRoutes.HandleFunc("", handler.GetChatsHandler).Methods("GET")
	chatRoutes.HandleFunc("/{chatId}", handler.GetChatDetailsHandler).Methods("GET")
	chatRoutes.HandleFunc("/{chatId}", handler.DeleteChatHandler).Methods("DELETE")
	chatRoutes.HandleFunc("/{chatId}/messages", handler.GetMessagesHandler).Methods("GET")
	chatRoutes.HandleFunc("/{chatId}/send", handler.SendMessageHandler).Methods("POST")
	chatRoutes.HandleFunc("/{chatId}/participants", handler.AddParticipantHandler).Methods("POST")
	chatRoutes.HandleFunc("/{chatId}/participants/{participantId}", handler.RemoveParticipantHandler).Methods("DELETE")
	chatRoutes.HandleFunc("/messages/{messageId}/unsend", handler.UnsendMessageHandler).Methods("DELETE")
	chatRoutes.HandleFunc("/search", handler.SearchMessagesHandler).Methods("GET")
}
