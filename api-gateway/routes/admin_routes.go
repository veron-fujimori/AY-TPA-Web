package routes

import (
	"github.com/Acad600-TPA/WEB-VM-242/api-gateway/handler"
	"github.com/Acad600-TPA/WEB-VM-242/api-gateway/middleware"
	"github.com/gorilla/mux"
)

func RegisterAdminRoutes(router *mux.Router) {
	// Admin routes require authentication and admin privileges
	adminRoutes := router.PathPrefix("/api/admin").Subrouter()
	adminRoutes.Use(middleware.AuthMiddleware)
	adminRoutes.Use(middleware.AdminMiddleware)

	// User management endpoints
	adminRoutes.HandleFunc("/users", handler.AdminGetUsersHandler).Methods("GET")
	adminRoutes.HandleFunc("/users/{userId}/ban", handler.AdminBanUserHandler).Methods("POST")
	adminRoutes.HandleFunc("/users/{userId}/unban", handler.AdminUnbanUserHandler).Methods("POST")
	adminRoutes.HandleFunc("/users/{userId}/promote", handler.AdminPromoteUserHandler).Methods("POST")

	// Report management endpoints
	adminRoutes.HandleFunc("/reports", handler.AdminGetReportsHandler).Methods("GET")
	adminRoutes.HandleFunc("/reports/all", handler.AdminGetAllReportsHandler).Methods("GET")
	adminRoutes.HandleFunc("/reports/users/{userID}", handler.AdminGetUserReportsHandler).Methods("GET")
	adminRoutes.HandleFunc("/reports/{reportId}/status", handler.AdminUpdateReportStatusHandler).Methods("POST")

	// Premium request management endpoints
	adminRoutes.HandleFunc("/premium/requests", handler.AdminGetPremiumRequestsHandler).Methods("GET")
	adminRoutes.HandleFunc("/premium/requests/{requestId}/status", handler.AdminUpdatePremiumRequestStatusHandler).Methods("POST")

	// Community management endpoints
	adminRoutes.HandleFunc("/communities/pending", handler.AdminGetPendingCommunitiesHandler).Methods("GET")
	adminRoutes.HandleFunc("/communities/{communityId}/approve", handler.AdminApproveCommunityHandler).Methods("POST")
	adminRoutes.HandleFunc("/communities/{communityId}/reject", handler.AdminRejectCommunityHandler).Methods("POST")
	// Thread category management endpoints
	adminRoutes.HandleFunc("/categories/threads", handler.AdminGetCategoriesHandler).Methods("GET")
	adminRoutes.HandleFunc("/categories/threads", handler.AdminCreateCategoryHandler).Methods("POST")
	adminRoutes.HandleFunc("/categories/threads/{categoryId}", handler.AdminUpdateThreadCategoryHandler).Methods("PUT")
	adminRoutes.HandleFunc("/categories/threads/{categoryId}", handler.AdminDeleteThreadCategoryHandler).Methods("DELETE")
	// Community category management endpoints
	adminRoutes.HandleFunc("/categories/communities", handler.AdminGetCommunityCategories).Methods("GET")
	adminRoutes.HandleFunc("/categories/communities", handler.AdminCreateCommunityCategory).Methods("POST")
	adminRoutes.HandleFunc("/categories/communities/{categoryId}", handler.AdminUpdateCommunityCategory).Methods("PUT")
	adminRoutes.HandleFunc("/categories/communities/{categoryId}", handler.AdminDeleteCommunityCategory).Methods("DELETE")

	// Newsletter management endpoints
	adminRoutes.HandleFunc("/newsletter/subscribers", handler.AdminGetNewsletterSubscribersHandler).Methods("GET")
	adminRoutes.HandleFunc("/newsletter/send", handler.AdminSendNewsletterHandler).Methods("POST")

	// Dashboard stats endpoint
	adminRoutes.HandleFunc("/stats", handler.AdminGetDashboardStatsHandler).Methods("GET")
}
