package routes

import (
	"github.com/Acad600-TPA/WEB-VM-242/api-gateway/handler"
	"github.com/gorilla/mux"
)

func RegisterFaceVerificationRoutes(router *mux.Router) {
	router.HandleFunc("/api/face/verify", handler.VerifyFaceHandler).Methods("POST", "OPTIONS")
}
