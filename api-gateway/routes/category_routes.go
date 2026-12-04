package routes

import (
	"net/http"

	"github.com/Acad600-TPA/WEB-VM-242/api-gateway/handler"
	"github.com/Acad600-TPA/WEB-VM-242/api-gateway/middleware"
	"github.com/gorilla/mux"
)

func RegisterCategoryRoutes(router *mux.Router) {
	router.Handle("/categories", middleware.AuthMiddleware(http.HandlerFunc(handler.GetCategoriesHandler))).Methods("GET")
}
