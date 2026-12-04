package routes

import (
	"net/http"

	"github.com/Acad600-TPA/WEB-VM-242/api-gateway/handler"
	"github.com/Acad600-TPA/WEB-VM-242/api-gateway/middleware"
	"github.com/gorilla/mux"
)

func RegisterBookmarkRoutes(router *mux.Router) {
	router.Handle("/threads/{threadId}/bookmark", middleware.AuthMiddleware(http.HandlerFunc(handler.BookmarkThreadHandler))).Methods("POST")
	router.Handle("/threads/{threadId}/bookmark", middleware.AuthMiddleware(http.HandlerFunc(handler.UnbookmarkThreadHandler))).Methods("DELETE")
	router.Handle("/user/bookmarks", middleware.AuthMiddleware(http.HandlerFunc(handler.GetBookmarkedThreadsHandler))).Methods("GET")
}
