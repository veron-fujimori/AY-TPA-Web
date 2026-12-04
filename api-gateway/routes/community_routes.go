package routes

import (
	"net/http"

	"github.com/Acad600-TPA/WEB-VM-242/api-gateway/handler"
	"github.com/Acad600-TPA/WEB-VM-242/api-gateway/middleware"
	"github.com/gorilla/mux"
)

// RegisterCommunityRoutes sets up routes related to communities
func RegisterCommunityRoutes(router *mux.Router) {
	// GET /communities/joined - Get joined communities
	router.Handle("/communities/joined",
		middleware.AuthMiddleware(http.HandlerFunc(handler.GetJoinedCommunities))).Methods("GET")

	// GET /communities/pending-requests - Get pending join requests
	router.Handle("/communities/pending-requests",
		middleware.AuthMiddleware(http.HandlerFunc(handler.GetPendingJoinRequests))).Methods("GET")

	// GET /communities/available - Get available communities to join
	router.Handle("/communities/available",
		middleware.AuthMiddleware(http.HandlerFunc(handler.GetAvailableCommunities))).Methods("GET")

	// POST /communities - Create new community
	router.Handle("/communities",
		middleware.AuthMiddleware(http.HandlerFunc(handler.CreateCommunity))).Methods("POST")

	// POST /communities/join - Request to join community
	router.Handle("/communities/join",
		middleware.AuthMiddleware(http.HandlerFunc(handler.RequestToJoinCommunity))).Methods("POST")

	// POST /communities/search - Search communities
	router.Handle("/communities/search",
		middleware.AuthMiddleware(http.HandlerFunc(handler.SearchCommunities))).Methods("POST")

	// GET /communities/{id} - Get community details
	router.Handle("/communities/{id}",
		middleware.AuthMiddleware(http.HandlerFunc(handler.GetCommunityDetails))).Methods("GET")
	// GET /communities/{id}/members - Get community members
	router.Handle("/communities/{id}/members",
		middleware.AuthMiddleware(http.HandlerFunc(handler.GetCommunityMembers))).Methods("GET")
	// GET /communities/{id}/top-members - Get top community members sorted by follower count
	router.Handle("/communities/{id}/top-members",
		middleware.AuthMiddleware(http.HandlerFunc(handler.GetCommunityTopMembers))).Methods("GET")
	// GET /communities/{id}/threads - Get community threads
	router.Handle("/communities/{id}/threads",
		middleware.AuthMiddleware(http.HandlerFunc(handler.GetCommunityThreads))).Methods("GET")

	// GET /communities/{id}/media - Get community media
	router.Handle("/communities/{id}/media",
		middleware.AuthMiddleware(http.HandlerFunc(handler.GetCommunityMedia))).Methods("GET")

	// POST /communities/{id}/manage-member - Manage community member (promote/demote/remove)
	router.Handle("/communities/{id}/manage-member",
		middleware.AuthMiddleware(http.HandlerFunc(handler.ManageCommunityMember))).Methods("POST")

	// Admin routes for community management
	// POST /communities/approve - Approve community (Admin only)
	router.Handle("/communities/approve",
		middleware.AuthMiddleware(http.HandlerFunc(handler.ApproveCommunity))).Methods("POST")

	// GET /communities/pending - Get pending communities (Admin only)
	router.Handle("/communities/pending",
		middleware.AuthMiddleware(http.HandlerFunc(handler.GetPendingCommunities))).Methods("GET")

	// GET /communities/{id}/join-requests - Get join requests for a specific community
	router.Handle("/communities/{id}/join-requests",
		middleware.AuthMiddleware(http.HandlerFunc(handler.GetCommunityJoinRequests))).Methods("GET")

	// POST /communities/{id}/join-requests/handle - Handle join request (approve/reject)
	router.Handle("/communities/{id}/join-requests/handle",
		middleware.AuthMiddleware(http.HandlerFunc(handler.HandleJoinRequest))).Methods("POST")
}
