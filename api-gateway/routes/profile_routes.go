package routes

import (
	"net/http"

	"github.com/Acad600-TPA/WEB-VM-242/api-gateway/handler"
	"github.com/Acad600-TPA/WEB-VM-242/api-gateway/middleware"
	"github.com/gorilla/mux"
)

func RegisterProfileRoute(router *mux.Router) {
	router.Handle("/users/profile/{username}", middleware.AuthMiddleware(http.HandlerFunc(handler.GetUserProfileHandler))).Methods("GET")
	router.Handle("/users/profile", middleware.AuthMiddleware(http.HandlerFunc(handler.UpdateUserProfileHandler))).Methods("PUT")

	router.Handle("/users/profile/follow/{username}", middleware.AuthMiddleware(http.HandlerFunc(handler.FollowUserHandler))).Methods("POST")
	router.Handle("/users/profile/unfollow/{username}", middleware.AuthMiddleware(http.HandlerFunc(handler.UnfollowUserHandler))).Methods("POST")

	router.Handle("/users/{username}/followers", middleware.AuthMiddleware(http.HandlerFunc(handler.GetUserFollowersHandler))).Methods("GET")
	router.Handle("/users/{username}/following", middleware.AuthMiddleware(http.HandlerFunc(handler.GetUserFollowingHandler))).Methods("GET")

	router.Handle("/users/search", middleware.AuthMiddleware(http.HandlerFunc(handler.SearchUsersHandler))).Methods("GET")

	// Block and Unblock routes
	router.Handle("/users/profile/block/{username}", middleware.AuthMiddleware(http.HandlerFunc(handler.BlockUserHandler))).Methods("POST")
	router.Handle("/users/profile/unblock/{username}", middleware.AuthMiddleware(http.HandlerFunc(handler.UnblockUserHandler))).Methods("POST")
	router.Handle("/users/profile/block-status/{username}", middleware.AuthMiddleware(http.HandlerFunc(handler.IsUserBlockedHandler))).Methods("GET")
	router.Handle("/users/blocked", middleware.AuthMiddleware(http.HandlerFunc(handler.GetBlockedUsersHandler))).Methods("GET")

	// Report routes
	router.Handle("/users/profile/report/{username}", middleware.AuthMiddleware(http.HandlerFunc(handler.ReportUserHandler))).Methods("POST")
}
