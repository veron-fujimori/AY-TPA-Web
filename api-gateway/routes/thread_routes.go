package routes

import (
	"github.com/Acad600-TPA/WEB-VM-242/api-gateway/handler"
	"github.com/Acad600-TPA/WEB-VM-242/api-gateway/middleware"
	"github.com/gorilla/mux"
)

func RegisterThreadRoutes(router *mux.Router) {
	authenticatedRoutes := router.PathPrefix("/").Subrouter()
	authenticatedRoutes.Use(middleware.AuthMiddleware)

	authenticatedRoutes.HandleFunc("/threads", handler.CreateThreadHandler).Methods("POST")
	authenticatedRoutes.HandleFunc("/threads", handler.GetThreadsHandler).Methods("GET")
	authenticatedRoutes.HandleFunc("/threads/following", handler.GetThreadsHandler).Methods("GET")
	authenticatedRoutes.HandleFunc("/threads/user/{username}", handler.GetUserThreadsByUsernameHandler).Methods("GET")
	authenticatedRoutes.HandleFunc("/threads/replies/user/{username}", handler.GetUserRepliesByUsernameHandler).Methods("GET")
	authenticatedRoutes.HandleFunc("/threads/likes/user/{username}", handler.GetUserLikesByUsernameHandler).Methods("GET")
	authenticatedRoutes.HandleFunc("/threads/media/user/{username}", handler.GetUserMediaByUsernameHandler).Methods("GET")

	// Put specific routes before parameterized routes to avoid conflicts
	authenticatedRoutes.HandleFunc("/threads/trending-hashtags", handler.GetTrendingHashtagsHandler).Methods("GET")

	authenticatedRoutes.HandleFunc("/threads/{threadId}", handler.GetThreadDetailHandler).Methods("GET")
	authenticatedRoutes.HandleFunc("/threads/{threadId}", handler.DeleteThreadHandler).Methods("DELETE")
	authenticatedRoutes.HandleFunc("/threads/{threadId}/interact", handler.InteractThreadHandler).Methods("POST")
	authenticatedRoutes.HandleFunc("/threads/{threadId}/pin", handler.PinThreadHandler).Methods("POST")
	authenticatedRoutes.HandleFunc("/threads/{threadId}/unpin", handler.UnpinThreadHandler).Methods("POST")

	authenticatedRoutes.HandleFunc("/threads/{parentThreadId}/replies", handler.CreateReplyHandler).Methods("POST")
	authenticatedRoutes.HandleFunc("/threads/{threadId}/replies", handler.GetRepliesHandler).Methods("GET")
}
