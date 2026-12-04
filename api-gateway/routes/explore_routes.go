package routes

import (
	"github.com/Acad600-TPA/WEB-VM-242/api-gateway/handler"
	"github.com/Acad600-TPA/WEB-VM-242/api-gateway/middleware"
	"github.com/gorilla/mux"
)

func RegisterExploreRoutes(router *mux.Router) {
	// Create a subrouter for explore endpoints
	exploreRouter := router.PathPrefix("/explore").Subrouter()

	// Apply authentication middleware to all explore routes
	exploreRouter.Use(middleware.AuthMiddleware)

	// Search endpoints
	exploreRouter.HandleFunc("/users", handler.ExploreSearchUsersHandler).Methods("GET")
	exploreRouter.HandleFunc("/threads", handler.ExploreSearchThreadsHandler).Methods("GET")
	exploreRouter.HandleFunc("/media", handler.ExploreSearchMediaHandler).Methods("GET")
	exploreRouter.HandleFunc("/communities", handler.ExploreSearchCommunitiesHandler).Methods("GET")

	// Trending endpoints
	exploreRouter.HandleFunc("/trending/hashtags", handler.ExploreTrendingHashtagsHandler).Methods("GET")
	exploreRouter.HandleFunc("/top-users", handler.GetTopUsersHandler).Methods("GET")

	// Hashtag endpoints
	exploreRouter.HandleFunc("/hashtag/threads", handler.ExploreHashtagThreadsHandler).Methods("GET")
}
