package routes

import (
	"github.com/Acad600-TPA/WEB-VM-242/api-gateway/handler"
	"github.com/Acad600-TPA/WEB-VM-242/api-gateway/middleware"
	"github.com/gorilla/mux"
)

func RegisterAuthRoutes(router *mux.Router) {
	// Public routes (accessible to both authenticated and unauthenticated users)

	guestRoutes := router.NewRoute().Subrouter()
	guestRoutes.Use(middleware.GuestOnlyMiddleware)

	guestRoutes.HandleFunc("/login", handler.LoginUserHandler).Methods("POST")
	guestRoutes.HandleFunc("/register", handler.RegisterUserHandler).Methods("POST")
	guestRoutes.HandleFunc("/send-verification-code", handler.SendVerificationCodeHandler).Methods("POST")
	guestRoutes.HandleFunc("/verify-code", handler.VerifyCodeHandler).Methods("POST")
	guestRoutes.HandleFunc("/find-forgotten-account", handler.FindForgottenAccountHandler).Methods("POST")
	guestRoutes.HandleFunc("/verify-security-answer", handler.VerifySecurityAnswerHandler).Methods("POST")
	guestRoutes.HandleFunc("/reset-forgotten-password", handler.ResetForgottenPasswordHandler).Methods("POST")
	guestRoutes.HandleFunc("/refresh-token", handler.RefreshTokenHandler).Methods("POST")
	authenticatedRoutes := router.PathPrefix("/").Subrouter()
	authenticatedRoutes.Use(middleware.AuthMiddleware)
	authenticatedRoutes.HandleFunc("/users/me", handler.GetMeHandler).Methods("GET")
	authenticatedRoutes.HandleFunc("/validate-token", handler.ValidateTokenHandler).Methods("POST")
	authenticatedRoutes.HandleFunc("/user/top-follower", handler.GetTopUsersHandler).Methods("GET")
	authenticatedRoutes.HandleFunc("/complete-google-profile", handler.CompleteGoogleUserProfileHandler).Methods("POST")

	oauthRoutes := router.PathPrefix("/google").Subrouter()
	oauthRoutes.HandleFunc("/login", handler.GoogleLoginHandler).Methods("GET")
	oauthRoutes.HandleFunc("/callback", handler.GoogleCallbackHandler).Methods("GET")
}
