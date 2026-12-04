package handler

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Acad600-TPA/WEB-VM-242/api-gateway/config"
	utils "github.com/Acad600-TPA/WEB-VM-242/api-gateway/lib/utils"
	"github.com/Acad600-TPA/WEB-VM-242/api-gateway/models"
	pbUser "github.com/Acad600-TPA/WEB-VM-242/api-gateway/proto/user"
	"github.com/gorilla/mux"
	"github.com/sirupsen/logrus"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	googleOauth2 "google.golang.org/api/oauth2/v2"
	"google.golang.org/api/option"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

var googleOauthConfig *oauth2.Config

func SetupGoogleOauth() {
	if config.GoogleClientID == "" || config.GoogleClientSecret == "" || config.GoogleRedirectURL == "" || config.FrontendOAuthCallbackURL == "" {
		config.LogWarn("Google OAuth environment variables not fully set", logrus.Fields{
			"handler": "SetupGoogleOauth",
			"message": "Google login may be disabled",
		})
		googleOauthConfig = nil
		return
	}
	googleOauthConfig = &oauth2.Config{
		RedirectURL:  config.GoogleRedirectURL,
		ClientID:     config.GoogleClientID,
		ClientSecret: config.GoogleClientSecret,
		Scopes:       []string{"https://www.googleapis.com/auth/userinfo.email", "https://www.googleapis.com/auth/userinfo.profile", "openid"},
		Endpoint:     google.Endpoint,
	}
	config.LogInfo("Google OAuth configured successfully", logrus.Fields{
		"handler": "SetupGoogleOauth",
	})
}

// RegisterUserHandler handles user registration
func RegisterUserHandler(w http.ResponseWriter, r *http.Request) {
	var requestBody models.RegisterRequest
	if !utils.HandleRequestBody(w, r, &requestBody) {
		return
	}

	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	registerReq := &pbUser.RegisterUserRequest{
		Name:             requestBody.Name,
		Username:         requestBody.Username,
		Email:            requestBody.Email,
		Password:         requestBody.Password,
		ConfirmPassword:  requestBody.ConfirmPassword,
		Gender:           requestBody.Gender,
		ProfilePicture:   requestBody.ProfilePicture,
		Banner:           requestBody.Banner,
		DateOfBirth:      requestBody.DateOfBirth.Format("2006-01-02"),
		IsSubscribe:      requestBody.IsSubscribe,
		SecurityQuestion: requestBody.SecurityQuestion,
		SecurityAnswer:   requestBody.SecurityAnswer,
	}

	user, err := config.UserServiceClient.RegisterUser(ctx, registerReq)

	if utils.HandleGrpcError(w, err, "Gagal registrasi user") {
		return
	}

	utils.SendSuccessResponse(w, http.StatusCreated, models.RegisterResponse{
		ID: string(user.GetId()),
	})
}

// LoginUserHandler handles user authentication
// @Summary User login
// @Description Authenticate user and return JWT access token
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body models.LoginRequest true "User login credentials"
// @Success 200 {object} models.ApiResponse{data=models.LoginResponse} "Login successful with JWT token"
// @Failure 400 {object} models.ApiResponse "Invalid request data"
// @Failure 401 {object} models.ApiResponse "Invalid credentials"
// @Failure 500 {object} models.ApiResponse "Internal server error"
// @Router /login [post]
func LoginUserHandler(w http.ResponseWriter, r *http.Request) {
	var requestBody models.LoginRequest
	if !utils.HandleRequestBody(w, r, &requestBody) {
		return
	}
	if requestBody.Email == "" || requestBody.Password == "" {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Email dan Password diperlukan.")
		return
	}

	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	loginReq := &pbUser.LoginUserRequest{
		Email:    requestBody.Email,
		Password: requestBody.Password,
	}

	loginResp, err := config.UserServiceClient.LoginUser(ctx, loginReq)

	if utils.HandleGrpcError(w, err, "Login gagal") {
		return
	}

	utils.SendSuccessResponse(w, http.StatusOK, models.LoginResponse{
		AccessToken:  loginResp.GetAccessToken(),
		RefreshToken: loginResp.GetRefreshToken(),
	})
}

// RefreshTokenHandler handles token refresh
func RefreshTokenHandler(w http.ResponseWriter, r *http.Request) {
	var requestBody models.RefreshTokenRequest
	if !utils.HandleRequestBody(w, r, &requestBody) {
		return
	}
	if requestBody.RefreshToken == "" {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Refresh token diperlukan.")
		return
	}

	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	refreshReq := &pbUser.RefreshTokenRequest{
		RefreshToken: requestBody.RefreshToken,
	}

	refreshResp, err := config.UserServiceClient.RefreshToken(ctx, refreshReq)

	if utils.HandleGrpcError(w, err, "Gagal refresh token") {
		return
	}

	utils.SendSuccessResponse(w, http.StatusOK, models.RefreshTokenResponse{
		AccessToken:  refreshResp.GetAccessToken(),
		RefreshToken: refreshResp.GetRefreshToken(),
	})
}

// ValidateTokenHandler validates authentication token
func ValidateTokenHandler(w http.ResponseWriter, r *http.Request) {
	userID := utils.GetUserIDFromContext(r.Context())
	if userID == "" {
		config.LogErrorMsg("User ID missing from context after AuthMiddleware", logrus.Fields{
			"handler": "ValidateTokenHandler",
		})
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Sesi tidak valid atau token tidak ditemukan.")
		return
	}
	config.LogInfo("Received token validation request", logrus.Fields{
		"handler": "ValidateTokenHandler",
		"user_id": userID,
	})

	grpcReq := &pbUser.GetMeRequest{}

	md := metadata.New(map[string]string{"user_id": userID})
	ctxWithMetadata := metadata.NewOutgoingContext(r.Context(), md)
	ctx, cancel := utils.WithTimeoutFromContext(ctxWithMetadata, utils.DefaultTimeout)
	defer cancel()

	config.LogDebug("Calling user service GetMe", logrus.Fields{
		"handler": "ValidateTokenHandler",
		"user_id": userID,
	})
	grpcResp, err := config.UserServiceClient.GetMe(ctx, grpcReq)

	if err != nil {
		config.LogError(err, logrus.Fields{
			"handler": "ValidateTokenHandler",
			"user_id": userID,
		}, "UserServiceClient.GetMe failed")
		if s, ok := status.FromError(err); ok {
			switch s.Code() {
			case codes.NotFound:
				utils.SendErrorResponse(w, http.StatusUnauthorized, "Pengguna terkait token tidak ditemukan.")
				return
			case codes.PermissionDenied:
				utils.SendErrorResponse(w, http.StatusForbidden, s.Message())
				return
			case codes.Unauthenticated:
				utils.SendErrorResponse(w, http.StatusUnauthorized, s.Message())
				return
			}
		}
		utils.SendErrorResponse(w, http.StatusInternalServerError, "Gagal memvalidasi sesi.")
		return
	}

	if grpcResp.GetUser() == nil {
		config.LogErrorMsg("User service returned nil user data", logrus.Fields{
			"handler": "ValidateTokenHandler",
			"user_id": userID,
		})
		utils.SendErrorResponse(w, http.StatusInternalServerError, "Gagal memproses data validasi.")
		return
	}

	userProto := grpcResp.GetUser()
	userDataForFrontend := mapUserProtoToApiResponse(userProto)

	responsePayload := map[string]interface{}{
		"user": userDataForFrontend,
	}
	utils.SendSuccessResponse(w, http.StatusOK, responsePayload)
	config.LogInfo("Token validation successful", logrus.Fields{
		"handler": "ValidateTokenHandler",
		"user_id": userID,
	})
}

func mapUserProtoToApiResponse(userProto *pbUser.UserProfileInfo) models.UserProfileApiResponse {
	if userProto == nil {
		return models.UserProfileApiResponse{}
	}
	dob := ""
	if userProto.GetDateOfBirth() != "" {
		dob = userProto.GetDateOfBirth()
	}
	createdAt := time.Time{}
	if userProto.GetCreatedAt() != nil {
		createdAt = userProto.GetCreatedAt().AsTime()
	}

	return models.UserProfileApiResponse{
		ID:             userProto.GetId(),
		Name:           userProto.GetName(),
		Username:       userProto.GetUsername(),
		Email:          userProto.GetEmail(),
		Gender:         userProto.GetGender(),
		DateOfBirth:    dob,
		Bio:            userProto.GetBio(),
		ProfilePicture: userProto.GetProfilePicture(),
		Banner:         userProto.GetBanner(),
		CreatedAt:      createdAt,
		IsVerified:     userProto.GetIsVerified(),
		IsPrivate:      userProto.GetIsPrivate(),
		IsAdmin:        userProto.GetIsAdmin(),
	}
}

func SendVerificationCodeHandler(w http.ResponseWriter, r *http.Request) {
	var requestBody models.SendVerificationCodeRequest
	if !utils.HandleRequestBody(w, r, &requestBody) {
		return
	}
	if requestBody.Email == "" {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Email diperlukan.")
		return
	}

	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	req := &pbUser.SendVerificationCodeRequest{
		Email: requestBody.Email,
	}

	_, err := config.UserServiceClient.SendVerificationCode(ctx, req)

	if utils.HandleGrpcError(w, err, "Gagal mengirim kode verifikasi") {
		return
	}
	utils.SendSuccessResponse(w, http.StatusOK, models.SendVerificationCodeResponse{
		Success: true,
		Message: "Kode verifikasi telah dikirim (cek email Anda)",
	})
}

func VerifyCodeHandler(w http.ResponseWriter, r *http.Request) {
	var requestBody models.VerifyCodeRequest
	if !utils.HandleRequestBody(w, r, &requestBody) {
		return
	}
	if requestBody.Email == "" || requestBody.Code == "" {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Email dan Kode diperlukan.")
		return
	}

	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	req := &pbUser.VerifyCodeRequest{
		Email: requestBody.Email,
		Code:  requestBody.Code,
	}

	resp, err := config.UserServiceClient.VerifyCode(ctx, req)

	if utils.HandleGrpcError(w, err, "Gagal memverifikasi kode") {
		return
	}

	if !resp.GetSuccess() {
		utils.SendErrorResponse(w, http.StatusBadRequest, resp.GetMessage())
		return
	}

	utils.SendSuccessResponse(w, http.StatusOK, models.VerificationCodeResponse{
		Success:     true,
		Message:     resp.GetMessage(),
		RedirectUrl: resp.GetRedirectUrl(),
	})
}

func GoogleLoginHandler(w http.ResponseWriter, r *http.Request) {
	if googleOauthConfig == nil {
		log.Println("GoogleLoginHandler: Google OAuth is not configured.")
		utils.SendErrorResponse(w, http.StatusInternalServerError, "Login dengan Google tidak tersedia.")
		return
	}

	state, err := utils.GenerateOauthState()
	if err != nil {
		log.Printf("ERROR: GoogleLoginHandler - generating oauth state: %v", err)
		utils.SendErrorResponse(w, http.StatusInternalServerError, "Gagal memulai proses login Google.")
		return
	}
	utils.SetOauthStateCookie(w, r, state)

	authURL := googleOauthConfig.AuthCodeURL(state, oauth2.AccessTypeOnline)
	log.Printf("GoogleLoginHandler: Redirecting user to Google. State: %s", state)
	http.Redirect(w, r, authURL, http.StatusTemporaryRedirect)
}

func GoogleCallbackHandler(w http.ResponseWriter, r *http.Request) {
	if googleOauthConfig == nil {
		log.Println("GoogleCallbackHandler: Google OAuth is not configured.")
		utils.RedirectToFrontendWithError(w, r, "Login Google tidak dikonfigurasi.")
		return
	}

	cookieState, err := r.Cookie(utils.OauthStateCookieName)
	queryState := r.URL.Query().Get("state")
	utils.ClearOauthStateCookie(w, r)

	if err != nil {
		log.Printf("ERROR: GoogleCallbackHandler - reading state cookie: %v", err)
		utils.RedirectToFrontendWithError(w, r, "Sesi login Google tidak valid.")
		return
	}
	if queryState == "" || queryState != cookieState.Value {
		log.Printf("ERROR: GoogleCallbackHandler - Invalid OAuth state. Cookie: '%s', Query: '%s'", cookieState.Value, queryState)
		utils.RedirectToFrontendWithError(w, r, "Status otentikasi Google tidak cocok.")
		return
	}

	code := r.URL.Query().Get("code")
	googleError := r.URL.Query().Get("error")

	if googleError != "" {
		log.Printf("ERROR: GoogleCallbackHandler - Google returned error: %s", googleError)
		utils.RedirectToFrontendWithError(w, r, fmt.Sprintf("Google menolak akses: %s", googleError))
		return
	}
	if code == "" {
		log.Println("ERROR: GoogleCallbackHandler - Code not found in callback query.")
		utils.RedirectToFrontendWithError(w, r, "Kode otentikasi dari Google tidak ditemukan.")
		return
	}
	log.Println("GoogleCallbackHandler: Received valid state and code. Exchanging code...")

	ctxEx, cancelEx := utils.WithTimeout(20 * time.Second)
	defer cancelEx()
	googleToken, err := googleOauthConfig.Exchange(ctxEx, code)
	if err != nil {
		log.Printf("ERROR: GoogleCallbackHandler - googleOauthConfig.Exchange() failed: %s", err)
		utils.RedirectToFrontendWithError(w, r, "Gagal verifikasi dengan Google.")
		return
	}
	log.Println("GoogleCallbackHandler: Code exchanged for Google token.")

	ctxInfo, cancelInfo := utils.WithTimeout(10 * time.Second)
	defer cancelInfo()
	googleUserInfo, err := getUserInfoFromGoogle(ctxInfo, googleToken)
	if err != nil {
		log.Printf("ERROR: GoogleCallbackHandler - getUserInfoFromGoogle failed: %v", err)
		utils.RedirectToFrontendWithError(w, r, "Gagal mendapatkan info pengguna dari Google.")
		return
	}
	log.Printf("GoogleCallbackHandler: Retrieved user info - Email: %s", googleUserInfo.Email)

	log.Printf("GoogleCallbackHandler: Calling User Service LoginOrRegisterGoogleUser for GoogleID: %s", googleUserInfo.ID)
	ctxGRPC, cancelGRPC := utils.WithTimeout(utils.DefaultTimeout)
	defer cancelGRPC()

	loginRegReq := &pbUser.LoginOrRegisterGoogleUserRequest{
		GoogleId: googleUserInfo.ID,
		Email:    googleUserInfo.Email,
		Name:     googleUserInfo.Name,
		Picture:  googleUserInfo.Picture,
	}
	loginResp, err := config.UserServiceClient.LoginOrRegisterGoogleUser(ctxGRPC, loginRegReq)

	if err != nil {
		log.Printf("ERROR: GoogleCallbackHandler - gRPC LoginOrRegisterGoogleUser failed: %v", err)
		errMsg := "Gagal memproses login/registrasi Google."
		if s, ok := status.FromError(err); ok {
			switch s.Code() {
			case codes.AlreadyExists:
				errMsg = fmt.Sprintf("Login Google Gagal: %s", s.Message())
				if errMsg == "" {
					errMsg = "Email ini sudah terhubung dengan akun Google lain."
				}
			case codes.PermissionDenied:
				errMsg = fmt.Sprintf("Login Google Gagal: %s", s.Message())
				if errMsg == "" {
					errMsg = "Akses ditolak untuk akun ini."
				}
			case codes.Internal:
				errMsg = "Terjadi masalah internal saat memproses login Google."
			default:
				if s.Message() != "" {
					errMsg = fmt.Sprintf("Login Google Gagal: %s", s.Message())
				}
			}
		}
		utils.RedirectToFrontendWithError(w, r, errMsg)
		return
	}
	log.Println("GoogleCallbackHandler: User Service processed login/register.")
	accessToken := loginResp.GetAccessToken()
	refreshToken := loginResp.GetRefreshToken()
	isNewUser := loginResp.GetIsNewUser() // Get the flag from user service

	if config.FrontendOAuthCallbackURL == "" {
		log.Println("ERROR: GoogleCallbackHandler - FrontendOAuthCallbackURL is not configured!")
		http.Error(w, "Konfigurasi callback frontend tidak lengkap.", http.StatusInternalServerError)
		return
	}

	// Simple logic: check the isNewUser flag from user service
	log.Printf("GoogleCallbackHandler: isNewUser flag from user service: %t", isNewUser)

	var redirectURL string
	if isNewUser {
		// New user - redirect to profile completion page
		redirectURL = fmt.Sprintf("%s#access_token=%s&refresh_token=%s&login_type=google&needs_profile_completion=true",
			config.FrontendOAuthCallbackURL,
			url.QueryEscape(accessToken),
			url.QueryEscape(refreshToken),
		)
		log.Printf("GoogleCallbackHandler: New Google user detected, redirecting to profile completion")
	} else {
		// Existing user - redirect to home normally
		redirectURL = fmt.Sprintf("%s#access_token=%s&refresh_token=%s&login_type=google",
			config.FrontendOAuthCallbackURL,
			url.QueryEscape(accessToken),
			url.QueryEscape(refreshToken),
		)
		log.Printf("GoogleCallbackHandler: Existing Google user, redirecting to home")
	}

	log.Printf("GoogleCallbackHandler: Final redirect URL: %s", redirectURL)
	log.Printf("GoogleCallbackHandler: Redirecting to frontend: %s", config.FrontendOAuthCallbackURL)
	http.Redirect(w, r, redirectURL, http.StatusSeeOther)
}

func getUserInfoFromGoogle(ctx context.Context, token *oauth2.Token) (*models.GoogleUserInfo, error) {
	if !token.Valid() {
		return nil, errors.New("token Google tidak valid atau sudah kadaluarsa")
	}
	httpClient := oauth2.NewClient(ctx, googleOauthConfig.TokenSource(ctx, token))
	oauth2Service, err := googleOauth2.NewService(ctx, option.WithHTTPClient(httpClient))
	if err != nil {
		return nil, fmt.Errorf("gagal membuat google oauth2 service: %w", err)
	}
	userinfo, err := oauth2Service.Userinfo.V2.Me.Get().Do()
	if err != nil {
		return nil, fmt.Errorf("gagal mendapatkan userinfo dari Google API: %w", err)
	}
	if userinfo.Id == "" || userinfo.Email == "" {
		return nil, errors.New("informasi ID atau Email tidak lengkap dari Google UserInfo")
	}
	return &models.GoogleUserInfo{
		ID:      userinfo.Id,
		Email:   userinfo.Email,
		Name:    userinfo.Name,
		Picture: userinfo.Picture,
	}, nil
}

func FindForgottenAccountHandler(w http.ResponseWriter, r *http.Request) {
	var requestBody models.FindAccountRequest
	if !utils.HandleRequestBody(w, r, &requestBody) {
		return
	}

	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	grpcReq := &pbUser.FindAccountByEmailRequest{
		Email: requestBody.Email,
	}

	grpcResp, err := config.UserServiceClient.FindAccountByEmail(ctx, grpcReq)

	if err != nil {
		if s, ok := status.FromError(err); ok && s.Code() == codes.NotFound {
			utils.SendErrorResponse(w, http.StatusNotFound, s.Message())
			return
		}
		if utils.HandleGrpcError(w, err, "Gagal mencari akun") {
			return
		}
	}

	utils.SendSuccessResponse(w, http.StatusOK, models.FindAccountResponse{
		SecurityQuestionText: grpcResp.GetSecurityQuestionText(),
	})
}

func VerifySecurityAnswerHandler(w http.ResponseWriter, r *http.Request) {
	var requestBody models.VerifyAnswerRequest
	if !utils.HandleRequestBody(w, r, &requestBody) {
		return
	}

	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	grpcReq := &pbUser.VerifySecurityAnswerRequest{
		Email:          requestBody.Email,
		SecurityAnswer: requestBody.SecurityAnswer,
	}

	grpcResp, err := config.UserServiceClient.VerifySecurityAnswer(ctx, grpcReq)

	if err != nil {
		if s, ok := status.FromError(err); ok {
			switch s.Code() {
			case codes.NotFound:
				utils.SendErrorResponse(w, http.StatusNotFound, s.Message())
				return
			case codes.Unauthenticated:
				utils.SendErrorResponse(w, http.StatusUnauthorized, s.Message())
				return
			case codes.PermissionDenied:
				utils.SendErrorResponse(w, http.StatusForbidden, s.Message())
				return
			case codes.FailedPrecondition:
				utils.SendErrorResponse(w, http.StatusPreconditionFailed, s.Message())
				return
			}
		}
		if utils.HandleGrpcError(w, err, "Gagal memverifikasi jawaban") {
			return
		}
	}

	if !grpcResp.GetSuccess() {
		log.Printf("WARN: VerifySecurityAnswerHandler - Service returned Success=false for email %s. Message: %s", requestBody.Email, grpcResp.GetMessage())
		utils.SendErrorResponse(w, http.StatusUnauthorized, grpcResp.GetMessage())
		return
	}

	utils.SendSuccessResponse(w, http.StatusOK, models.VerifyAnswerResponse{
		Success: true,
		Message: grpcResp.GetMessage(),
	})
}

func ResetForgottenPasswordHandler(w http.ResponseWriter, r *http.Request) {
	var requestBody models.ResetPasswordRequest
	if !utils.HandleRequestBody(w, r, &requestBody) {
		return
	}

	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	grpcReq := &pbUser.ResetForgottenPasswordRequest{
		Email:          requestBody.Email,
		SecurityAnswer: requestBody.SecurityAnswer,
		NewPassword:    requestBody.NewPassword,
	}

	grpcResp, err := config.UserServiceClient.ResetForgottenPassword(ctx, grpcReq)

	if err != nil {
		if s, ok := status.FromError(err); ok {
			switch s.Code() {
			case codes.NotFound:
				utils.SendErrorResponse(w, http.StatusNotFound, s.Message())
				return
			case codes.Unauthenticated:
				utils.SendErrorResponse(w, http.StatusUnauthorized, s.Message())
				return
			case codes.InvalidArgument:
				utils.SendErrorResponse(w, http.StatusBadRequest, s.Message())
				return
			case codes.PermissionDenied:
				utils.SendErrorResponse(w, http.StatusForbidden, s.Message())
				return
			case codes.FailedPrecondition:
				utils.SendErrorResponse(w, http.StatusPreconditionFailed, s.Message())
				return
			}
		}
		if utils.HandleGrpcError(w, err, "Gagal mereset password") {
			return
		}
	}

	if !grpcResp.GetSuccess() {
		log.Printf("WARN: ResetForgottenPasswordHandler - Service returned Success=false for email %s. Message: %s", requestBody.Email, grpcResp.GetMessage())
		utils.SendErrorResponse(w, http.StatusBadRequest, grpcResp.GetMessage())
		return
	}

	utils.SendSuccessResponse(w, http.StatusOK, models.ResetPasswordResponse{
		Success: true,
		Message: grpcResp.GetMessage(),
	})
}

// GetMeHandler handles getting the current user's profile
func GetMeHandler(w http.ResponseWriter, r *http.Request) {
	userID := utils.GetUserIDFromContext(r.Context())
	if userID == "" {
		log.Println("ERROR: GetMeHandler - UserID missing from context after AuthMiddleware!")
		utils.SendErrorResponse(w, http.StatusInternalServerError, "Gagal mengambil informasi sesi pengguna.")
		return
	}
	log.Printf("API Gateway: Received GET /users/me request for UserID: %s", userID)

	grpcReq := &pbUser.GetMeRequest{}

	md := metadata.New(map[string]string{"user_id": userID})
	ctxWithMetadata := metadata.NewOutgoingContext(r.Context(), md)

	ctx, cancel := utils.WithTimeoutFromContext(ctxWithMetadata, utils.DefaultTimeout)
	defer cancel()

	log.Printf("API Gateway: Calling UserServiceClient.GetMe for UserID: %s", userID)
	grpcResp, err := config.UserServiceClient.GetMe(ctx, grpcReq)

	if err != nil {
		if s, ok := status.FromError(err); ok {
			switch s.Code() {
			case codes.NotFound:
				utils.SendErrorResponse(w, http.StatusNotFound, "Pengguna tidak ditemukan.")
				return
			case codes.PermissionDenied:
				utils.SendErrorResponse(w, http.StatusForbidden, s.Message())
				return
			case codes.Unauthenticated:
				utils.SendErrorResponse(w, http.StatusUnauthorized, s.Message())
				return
			}
		}
		if utils.HandleGrpcError(w, err, "Gagal mengambil data profil") {
			return
		}
	}

	if grpcResp.GetUser() == nil {
		log.Println("ERROR: GetMeHandler - User Service returned success but user data is nil for UserID:", userID)
		utils.SendErrorResponse(w, http.StatusInternalServerError, "Gagal memproses data profil pengguna.")
		return
	}

	userProto := grpcResp.GetUser()
	apiResponse := models.UserProfileApiResponse{
		ID:             userProto.GetId(),
		Name:           userProto.GetName(),
		Username:       userProto.GetUsername(),
		Email:          userProto.GetEmail(),
		Gender:         userProto.GetGender(),
		DateOfBirth:    userProto.GetDateOfBirth(),
		Bio:            userProto.GetBio(),
		ProfilePicture: userProto.GetProfilePicture(),
		Banner:         userProto.GetBanner(),
		CreatedAt:      userProto.GetCreatedAt().AsTime(),
		IsVerified:     userProto.GetIsVerified(),
		IsPrivate:      userProto.GetIsPrivate(),
		IsAdmin:        userProto.GetIsAdmin(),
	}

	utils.SendSuccessResponse(w, http.StatusOK, apiResponse)
}

// GetTopUsersHandler handles fetching top users
// @Summary Get top 3 users by follower count
// @Description Get top users ranked by follower count with optional limit
// @Tags Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param limit query int false "Number of users to return" default(3)
// @Success 200 {object} models.ApiResponse{data=map[string]interface{}} "Top users retrieved successfully"
// @Failure 401 {object} models.ApiResponse "Unauthorized"
// @Failure 500 {object} models.ApiResponse "Internal server error"
// @Router /explore/top-users [get]
func GetTopUsersHandler(w http.ResponseWriter, r *http.Request) {
	handlerName := "GetTopUsersHandler"
	log.Printf("[%s] Request received", handlerName)

	limit := r.URL.Query().Get("limit")
	if limit == "" {
		limit = "3"
	}
	log.Printf("[%s] Using limit: %s", handlerName, limit)

	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	log.Printf("[%s] Calling UserServiceClient.GetTopUsersFollowers with limit: %s", handlerName, limit)
	resp, err := config.UserServiceClient.GetTopUsersFollowers(ctx, &pbUser.GetTopUsersFollowerRequest{
		Limit: limit,
	})

	if utils.HandleGrpcError(w, err, "Failed to fetch top users") {
		log.Printf("ERROR [%s] gRPC call failed: %v", handlerName, err)
		return
	}

	log.Printf("[%s] gRPC response received successfully", handlerName)
	log.Printf("[%s] Number of users from gRPC: %d", handlerName, len(resp.Users))

	if resp.Users != nil && len(resp.Users) > 0 {
		log.Printf("[%s] First user sample: ID=%s, Name=%s, Username=%s, FollowerCount=%d",
			handlerName, resp.Users[0].GetId(), resp.Users[0].GetName(),
			resp.Users[0].GetUsername(), resp.Users[0].GetFollowerCount())
	}

	responseData := map[string]interface{}{
		"users": resp.Users,
	}
	log.Printf("[%s] Sending success response with %d users", handlerName, len(resp.Users))

	utils.SendSuccessResponse(w, http.StatusOK, responseData)
	log.Printf("[%s] Response sent successfully", handlerName)
}

// GetUserProfileHandler handles getting user profile by username
func GetUserProfileHandler(w http.ResponseWriter, r *http.Request) {

	vars := mux.Vars(r)
	username := vars["username"]

	if username == "" {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Username is required")
		return
	}

	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	authHeader := r.Header.Get("Authorization")
	var token string
	if authHeader != "" && strings.HasPrefix(authHeader, "Bearer ") {
		token = strings.TrimPrefix(authHeader, "Bearer ")
	}

	userReq := &pbUser.GetUserByUsernameRequest{
		Username: username,
		Token:    token,
	}

	log.Printf("GetUserProfileHandler: Fetching profile for username: %s", username)
	userResp, err := config.UserServiceClient.GetUserByUsername(ctx, userReq)

	if err != nil {
		if s, ok := status.FromError(err); ok {
			switch s.Code() {
			case codes.NotFound:
				utils.SendErrorResponse(w, http.StatusNotFound, "User not found")
				return
			case codes.PermissionDenied:
				utils.SendErrorResponse(w, http.StatusForbidden, s.Message())
				return
			default:
				log.Printf("Error fetching user profile: %v", err)
				utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to fetch profile")
				return
			}
		} else {
			log.Printf("Error fetching user profile: %v", err)
			utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to fetch profile")
			return
		}
	}

	profile := mapUserProfileResponse(userResp.GetProfile())

	resp := models.ApiResponse{
		Status: "success",
		Data: map[string]interface{}{
			"profile": profile,
		},
	}

	utils.SendSuccessResponse(w, http.StatusOK, resp)
}

// UpdateUserProfileHandler handles updating user profile
func UpdateUserProfileHandler(w http.ResponseWriter, r *http.Request) {

	userID := utils.GetUserIDFromContext(r.Context())
	if userID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Authentication required")
		return
	}

	var requestBody models.UpdateProfileRequest
	if !utils.HandleRequestBody(w, r, &requestBody) {
		return
	}

	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	updateReq := &pbUser.UpdateUserProfileRequest{
		UserId:         userID,
		Name:           requestBody.Name,
		Username:       requestBody.Username,
		Bio:            requestBody.Bio,
		ProfilePicture: requestBody.ProfilePicture,
		BannerImage:    requestBody.BannerImage,
		Gender:         requestBody.Gender,
		DateOfBirth:    requestBody.DateOfBirth,
		Password:       requestBody.Password,
	}

	updateResp, err := config.UserServiceClient.UpdateUserProfile(ctx, updateReq)

	if err != nil {
		if s, ok := status.FromError(err); ok {
			switch s.Code() {
			case codes.NotFound:
				utils.SendErrorResponse(w, http.StatusNotFound, "User not found")
				return
			case codes.AlreadyExists:
				utils.SendErrorResponse(w, http.StatusConflict, "Username already taken")
				return
			case codes.InvalidArgument:
				utils.SendErrorResponse(w, http.StatusBadRequest, s.Message())
				return
			default:
				log.Printf("Error updating user profile: %v", err)
				utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to update profile")
				return
			}
		} else {
			log.Printf("Error updating user profile: %v", err)
			utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to update profile")
			return
		}
	}

	updatedProfile := mapUserProfileResponse(updateResp.GetProfile())

	resp := models.ApiResponse{
		Status: "success",
		Data: map[string]interface{}{
			"user": updatedProfile,
		},
	}

	utils.SendSuccessResponse(w, http.StatusOK, resp)
}

func mapUserProfileResponse(profile *pbUser.UserProfileInfo) models.UserProfile {
	return models.UserProfile{
		ID:             profile.GetId(),
		Name:           profile.GetName(),
		Username:       profile.GetUsername(),
		Email:          profile.GetEmail(),
		Bio:            profile.GetBio(),
		ProfilePicture: profile.GetProfilePicture(),
		BannerImage:    profile.GetBanner(),
		Gender:         profile.GetGender(),
		IsVerified:     profile.GetIsVerified(),
		FollowerCount:  int(profile.GetFollowerCount()),
		FollowingCount: int(profile.GetFollowingCount()),
		IsFollowing:    profile.GetIsFollowing(),
		JoinedAt:       profile.GetCreatedAt().AsTime().Format("2006-01-02T15:04:05Z07:00"),
		IsPremium:      profile.GetIsVerified(),
	}
}

func FollowUserHandler(w http.ResponseWriter, r *http.Request) {

	userID := utils.GetUserIDFromContext(r.Context())
	if userID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Authentication required")
		return
	}

	vars := mux.Vars(r)
	username := vars["username"]
	if username == "" {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Username is required")
		return
	}

	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	followReq := &pbUser.FollowUserRequest{
		FollowerUserId:   userID,
		FollowedUsername: username,
	}

	log.Printf("FollowUserHandler: User %s is following %s", userID, username)
	followResp, err := config.UserServiceClient.FollowUser(ctx, followReq)

	if err != nil {
		if s, ok := status.FromError(err); ok {
			switch s.Code() {
			case codes.NotFound:
				utils.SendErrorResponse(w, http.StatusNotFound, "User not found")
				return
			case codes.FailedPrecondition:
				utils.SendErrorResponse(w, http.StatusBadRequest, s.Message())
				return
			case codes.AlreadyExists:
				utils.SendErrorResponse(w, http.StatusConflict, "Already following this user")
				return
			default:
				log.Printf("Error following user: %v", err)
				utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to follow user")
				return
			}
		} else {
			log.Printf("Error following user: %v", err)
			utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to follow user")
			return
		}
	}

	utils.SendSuccessResponse(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": followResp.Message,
	})
}

func UnfollowUserHandler(w http.ResponseWriter, r *http.Request) {

	userID := utils.GetUserIDFromContext(r.Context())
	if userID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Authentication required")
		return
	}

	vars := mux.Vars(r)
	username := vars["username"]
	if username == "" {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Username is required")
		return
	}

	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	unfollowReq := &pbUser.UnfollowUserRequest{
		FollowerUserId:   userID,
		FollowedUsername: username,
	}

	log.Printf("UnfollowUserHandler: User %s is unfollowing %s", userID, username)
	unfollowResp, err := config.UserServiceClient.UnfollowUser(ctx, unfollowReq)

	if err != nil {
		if s, ok := status.FromError(err); ok {
			switch s.Code() {
			case codes.NotFound:
				utils.SendErrorResponse(w, http.StatusNotFound, "User not found")
				return
			case codes.FailedPrecondition:
				utils.SendErrorResponse(w, http.StatusBadRequest, s.Message())
				return
			default:
				log.Printf("Error unfollowing user: %v", err)
				utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to unfollow user")
				return
			}
		} else {
			log.Printf("Error unfollowing user: %v", err)
			utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to unfollow user")
			return
		}
	}

	utils.SendSuccessResponse(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": unfollowResp.Message,
	})
}

func GetUserFollowersHandler(w http.ResponseWriter, r *http.Request) {

	vars := mux.Vars(r)
	username := vars["username"]
	if username == "" {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Username is required")
		return
	}

	page, limit := utils.GetPaginationParams(r, 1, 10, 100)

	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	followersReq := &pbUser.GetUserFollowersRequest{
		Username: username,
		Page:     int32(page),
		Limit:    int32(limit),
	}

	log.Printf("GetUserFollowersHandler: Getting followers for %s (page %d, limit %d)", username, page, limit)
	followersResp, err := config.UserServiceClient.GetUserFollowers(ctx, followersReq)

	if err != nil {
		if s, ok := status.FromError(err); ok {
			switch s.Code() {
			case codes.NotFound:
				utils.SendErrorResponse(w, http.StatusNotFound, "User not found")
				return
			default:
				log.Printf("Error getting followers: %v", err)
				utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to get followers")
				return
			}
		} else {
			log.Printf("Error getting followers: %v", err)
			utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to get followers")
			return
		}
	}

	utils.SendSuccessResponse(w, http.StatusOK, map[string]interface{}{
		"users":   followersResp.Users,
		"hasMore": followersResp.HasMore,
	})
}

func GetUserFollowingHandler(w http.ResponseWriter, r *http.Request) {

	vars := mux.Vars(r)
	username := vars["username"]
	if username == "" {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Username is required")
		return
	}

	page, limit := utils.GetPaginationParams(r, 1, 10, 100)

	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	followingReq := &pbUser.GetUserFollowingRequest{
		Username: username,
		Page:     int32(page),
		Limit:    int32(limit),
	}

	log.Printf("GetUserFollowingHandler: Getting following for %s (page %d, limit %d)", username, page, limit)
	followingResp, err := config.UserServiceClient.GetUserFollowing(ctx, followingReq)

	if err != nil {
		if s, ok := status.FromError(err); ok {
			switch s.Code() {
			case codes.NotFound:
				utils.SendErrorResponse(w, http.StatusNotFound, "User not found")
				return
			default:
				log.Printf("Error getting following: %v", err)
				utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to get following")
				return
			}
		} else {
			log.Printf("Error getting following: %v", err)
			utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to get following")
			return
		}

	}

	utils.SendSuccessResponse(w, http.StatusOK, map[string]interface{}{
		"users":   followingResp.Users,
		"hasMore": followingResp.HasMore,
	})
}

func SearchUsersHandler(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("query")
	page, limit := utils.GetPaginationParams(r, 1, 10, 100)

	config.LogInfo("processing_user_search_request", logrus.Fields{
		"component": "user_handler",
		"operation": "search_users",
		"query":     query,
		"page":      page,
		"limit":     limit,
	})

	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	req := &pbUser.SearchUsersRequest{
		Query: query,
		Page:  int32(page),
		Limit: int32(limit),
	}

	config.LogDebug("calling_user_service_search", logrus.Fields{
		"component": "user_handler",
		"operation": "search_users",
		"service":   "user-service",
		"method":    "SearchUsers",
	})

	resp, err := config.UserServiceClient.SearchUsers(ctx, req)
	if err != nil {
		config.LogError(err, logrus.Fields{
			"component": "user_handler",
			"operation": "search_users",
			"service":   "user-service",
			"method":    "SearchUsers",
			"query":     query,
			"page":      page,
			"limit":     limit,
		}, "user_service_search_failed")
		utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to search users")
		return
	}

	users := make([]models.UserProfileApiResponse, 0, len(resp.Users))
	for _, u := range resp.Users {
		users = append(users, mapUserInfoToApiResponse(u))
	}

	config.LogInfo("user_search_completed_successfully", logrus.Fields{
		"component":   "user_handler",
		"operation":   "search_users",
		"query":       query,
		"page":        page,
		"limit":       limit,
		"users_found": len(users),
		"total_users": resp.Total,
		"has_more":    resp.HasMore,
	})

	utils.SendSuccessResponse(w, http.StatusOK, map[string]interface{}{
		"users":   users,
		"total":   resp.Total,
		"hasMore": resp.HasMore,
	})
}

func mapUserInfoToApiResponse(userInfo *pbUser.UserInfo) models.UserProfileApiResponse {
	if userInfo == nil {
		return models.UserProfileApiResponse{}
	}

	dob := ""
	if userInfo.GetDateOfBirth() != "" {
		dob = userInfo.GetDateOfBirth()
	}

	createdAt := time.Time{}
	if userInfo.GetCreatedAt() != nil {
		createdAt = userInfo.GetCreatedAt().AsTime()
	}

	return models.UserProfileApiResponse{
		ID:             userInfo.GetId(),
		Name:           userInfo.GetName(),
		Username:       userInfo.GetUsername(),
		Email:          userInfo.GetEmail(),
		Gender:         userInfo.GetGender(),
		DateOfBirth:    dob,
		Bio:            userInfo.GetBio(),
		ProfilePicture: userInfo.GetProfilePicture(),
		Banner:         userInfo.GetBanner(),
		CreatedAt:      createdAt,
		IsVerified:     userInfo.GetIsVerified(),
		IsPrivate:      userInfo.GetIsPrivate(),
		IsAdmin:        userInfo.GetIsAdmin(),
	}
}

// BlockUserHandler handles blocking a user
func BlockUserHandler(w http.ResponseWriter, r *http.Request) {
	userID := utils.GetUserIDFromContext(r.Context())
	if userID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	vars := mux.Vars(r)
	username := vars["username"]
	if username == "" {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Username is required")
		return
	}

	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	req := &pbUser.BlockUserRequest{
		BlockerUserId:   userID,
		BlockedUsername: username,
	}

	resp, err := config.UserServiceClient.BlockUser(ctx, req)
	if err != nil {
		if utils.HandleGrpcError(w, err, "Failed to block user") {
			return
		}
	}

	if !resp.Success {
		utils.SendErrorResponse(w, http.StatusBadRequest, resp.Message)
		return
	}

	utils.SendSuccessResponse(w, http.StatusOK, map[string]interface{}{
		"message": resp.Message,
	})
}

// UnblockUserHandler handles unblocking a user
func UnblockUserHandler(w http.ResponseWriter, r *http.Request) {
	userID := utils.GetUserIDFromContext(r.Context())
	if userID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	vars := mux.Vars(r)
	username := vars["username"]
	if username == "" {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Username is required")
		return
	}

	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	req := &pbUser.UnblockUserRequest{
		BlockerUserId:   userID,
		BlockedUsername: username,
	}

	resp, err := config.UserServiceClient.UnblockUser(ctx, req)
	if err != nil {
		if utils.HandleGrpcError(w, err, "Failed to unblock user") {
			return
		}
	}

	if !resp.Success {
		utils.SendErrorResponse(w, http.StatusBadRequest, resp.Message)
		return
	}

	utils.SendSuccessResponse(w, http.StatusOK, map[string]interface{}{
		"message": resp.Message,
	})
}

// IsUserBlockedHandler checks if a user is blocked
func IsUserBlockedHandler(w http.ResponseWriter, r *http.Request) {
	userID := utils.GetUserIDFromContext(r.Context())
	if userID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	vars := mux.Vars(r)
	username := vars["username"]
	if username == "" {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Username is required")
		return
	}

	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	req := &pbUser.IsUserBlockedRequest{
		UserId:         userID,
		TargetUsername: username,
	}

	resp, err := config.UserServiceClient.IsUserBlocked(ctx, req)
	if err != nil {
		if utils.HandleGrpcError(w, err, "Failed to check block status") {
			return
		}
	}

	utils.SendSuccessResponse(w, http.StatusOK, map[string]interface{}{
		"isBlocked": resp.IsBlocked,
		"blocksYou": resp.BlocksYou,
	})
}

// GetBlockedUsersHandler retrieves the list of blocked users
func GetBlockedUsersHandler(w http.ResponseWriter, r *http.Request) {
	userID := utils.GetUserIDFromContext(r.Context())
	if userID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	page, _ := utils.GetPaginationParams(r, 1, 20, 100)
	limit := 20 // Default limit

	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	req := &pbUser.GetBlockedUsersRequest{
		UserId: userID,
		Page:   int32(page),
		Limit:  int32(limit),
	}

	resp, err := config.UserServiceClient.GetBlockedUsers(ctx, req)
	if err != nil {
		if utils.HandleGrpcError(w, err, "Failed to get blocked users") {
			return
		}
	}

	blockedUsers := make([]models.UserProfileApiResponse, 0, len(resp.Users))
	for _, u := range resp.Users {
		blockedUsers = append(blockedUsers, mapUserInfoToApiResponse(u))
	}

	utils.SendSuccessResponse(w, http.StatusOK, map[string]interface{}{
		"blockedUsers": blockedUsers,
		"hasMore":      resp.HasMore,
		"total":        resp.Total,
	})
}

// ReportUserHandler handles reporting a user
func ReportUserHandler(w http.ResponseWriter, r *http.Request) {
	userID := utils.GetUserIDFromContext(r.Context())
	if userID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	vars := mux.Vars(r)
	username := vars["username"]
	if username == "" {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Username is required")
		return
	}

	var requestBody struct {
		Reason string `json:"reason"`
	}
	if !utils.HandleRequestBody(w, r, &requestBody) {
		return
	}

	if requestBody.Reason == "" {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Report reason is required")
		return
	}

	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	req := &pbUser.ReportUserRequest{
		ReporterUserId:   userID,
		ReportedUsername: username,
		Reason:           requestBody.Reason,
	}

	resp, err := config.UserServiceClient.ReportUser(ctx, req)
	if err != nil {
		if utils.HandleGrpcError(w, err, "Failed to report user") {
			return
		}
	}

	if !resp.Success {
		utils.SendErrorResponse(w, http.StatusBadRequest, resp.Message)
		return
	}

	utils.SendSuccessResponse(w, http.StatusOK, map[string]interface{}{
		"message": resp.Message,
	})
}

// CompleteGoogleUserProfileHandler handles profile completion for new Google users
func CompleteGoogleUserProfileHandler(w http.ResponseWriter, r *http.Request) {

	userID := utils.GetUserIDFromContext(r.Context())

	if userID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	var requestBody struct {
		DateOfBirth string `json:"dateOfBirth"`
		Gender      string `json:"gender"`
	}
	if !utils.HandleRequestBody(w, r, &requestBody) {
		return
	}

	// Validate required fields
	if requestBody.DateOfBirth == "" || requestBody.Gender == "" {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Semua field harus diisi")
		return
	}

	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	// Create metadata with user ID
	md := metadata.New(map[string]string{"user_id": userID})
	ctxWithMetadata := metadata.NewOutgoingContext(ctx, md)

	req := &pbUser.CompleteGoogleUserProfileRequest{
		DateOfBirth: requestBody.DateOfBirth,
		Gender:      requestBody.Gender,
	}

	resp, err := config.UserServiceClient.CompleteGoogleUserProfile(ctxWithMetadata, req)
	if err != nil {
		if utils.HandleGrpcError(w, err, "Gagal melengkapi profil") {
			return
		}
	}

	if !resp.Success {
		utils.SendErrorResponse(w, http.StatusBadRequest, resp.Message)
		return
	}

	utils.SendSuccessResponse(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": resp.Message})
}
