package routes

import (
	"net/http"

	"github.com/Acad600-TPA/WEB-VM-242/api-gateway/handler"
	"github.com/Acad600-TPA/WEB-VM-242/api-gateway/middleware"
	"github.com/gorilla/mux"
)

func RegiserPremiumRoute(router *mux.Router) {
	router.Handle("/users/premium/request", middleware.AuthMiddleware(http.HandlerFunc(handler.RequestPremiumVerificationHandler))).Methods("POST")
}
