package routes

import (
	"net/http"

	"github.com/Acad600-TPA/WEB-VM-242/api-gateway/middleware"
	"github.com/gorilla/mux"
)

func SetupRouter() http.Handler {
	r := mux.NewRouter()
	r.StrictSlash(true)
	RegisterAuthRoutes(r)
	RegisterThreadRoutes(r)
	RegisterCategoryRoutes(r)
	RegisterChatRoutes(r)
	RegisterCommunityRoutes(r)
	RegisterFaceVerificationRoutes(r)
	RegisterBookmarkRoutes(r)
	RegisterProfileRoute(r)
	RegiserPremiumRoute(r)
	RegisterExploreRoutes(r)
	RegisterAdminRoutes(r)

	r.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status": "success", "message": "API Gateway is running"}`))
	}).Methods("GET")

	handler := middleware.CorsMiddleware(middleware.LoggingMiddleware(r))
	return handler
}
