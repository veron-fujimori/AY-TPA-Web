package handler

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math/rand"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/Acad600-TPA/WEB-VM-242/services/user-service/config"
	"github.com/Acad600-TPA/WEB-VM-242/services/user-service/internal/domain"
	utils "github.com/Acad600-TPA/WEB-VM-242/services/user-service/internal/utils/encryption"
	"github.com/Acad600-TPA/WEB-VM-242/services/user-service/internal/utils/validation"
	pb "github.com/Acad600-TPA/WEB-VM-242/services/user-service/proto"
	"github.com/go-redis/redis/v8"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
	"gopkg.in/gomail.v2"
	"gorm.io/gorm"
)

const (
	verificationCodeExpiration = 5 * time.Minute
	verificationCodeLength     = 6
	bcryptCost                 = 12
)

type JWTCustomClaims struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}

type RefreshTokenClaims struct {
	UserID string `json:"user_id"`
	jwt.RegisteredClaims
}

type UserHandler struct {
	pb.UnimplementedUserServiceServer
	userRepo           domain.UserRepository
	cfg                *config.Config
	followRepo         domain.FollowRepository
	redisClient        *redis.Client
	premiumRequestRepo domain.PremiumRequestRepository
	blockRepo          domain.UserBlockRepository
	reportRepo         domain.UserReportRepository
}

func NewUserHandler(repo domain.UserRepository, followRepo domain.FollowRepository, premiumRequestRepo domain.PremiumRequestRepository,
	blockRepo domain.UserBlockRepository, reportRepo domain.UserReportRepository, cfg *config.Config, redisClient *redis.Client) *UserHandler {
	return &UserHandler{
		userRepo:           repo,
		cfg:                cfg,
		redisClient:        redisClient,
		followRepo:         followRepo,
		premiumRequestRepo: premiumRequestRepo,
		blockRepo:          blockRepo,
		reportRepo:         reportRepo,
	}
}

func (h *UserHandler) checkUserStatus(user *domain.User) error {
	if user == nil {
		return status.Error(codes.Internal, "Pengecekan status gagal: data pengguna tidak valid")
	}
	if user.IsBanned {
		return status.Error(codes.PermissionDenied, "Akun Anda telah dibanned.")
	}
	if user.IsDeactivated {
		return status.Error(codes.PermissionDenied, "Akun Anda telah dinonaktifkan.")
	}
	if !user.IsEmailVerified {
		return status.Error(codes.PermissionDenied, "Akun Anda belum diverifikasi.")
	}

	return nil
}

func (h *UserHandler) generateTokens(user *domain.User) (*pb.LoginUserResponse, error) {
	return h.generateTokensWithNewUserFlag(user, false)
}

func (h *UserHandler) generateTokensWithNewUserFlag(user *domain.User, isNewUser bool) (*pb.LoginUserResponse, error) {
	if user == nil {
		return nil, status.Error(codes.Internal, "Gagal membuat token: data pengguna tidak valid")
	}
	if h.cfg.JWTSecret == "" {
		log.Println("FATAL ERROR: JWTSecret is not configured in User Service!")
		return nil, status.Error(codes.Internal, "Konfigurasi server bermasalah (JWT Secret)")
	}

	userIDStr := user.ID.String()

	accessExpirationTime := time.Now().Add(h.cfg.AccessTokenExp)
	accessClaims := &JWTCustomClaims{
		UserID:   userIDStr,
		Username: user.Username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(accessExpirationTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Subject:   userIDStr,
			Issuer:    h.cfg.AppName,
		},
	}
	accessTokenJwt := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)
	accessToken, err := accessTokenJwt.SignedString([]byte(h.cfg.JWTSecret))
	if err != nil {
		log.Printf("ERROR: Failed to sign access token for UserID %s: %v", userIDStr, err)
		return nil, status.Errorf(codes.Internal, "Gagal memproses login (pembuatan access token)")
	}

	refreshExpirationTime := time.Now().Add(h.cfg.RefreshTokenExp)
	refreshClaims := &RefreshTokenClaims{
		UserID: userIDStr,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(refreshExpirationTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Subject:   userIDStr,
			Issuer:    h.cfg.AppName,
		},
	}
	refreshJWT := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)
	refreshToken, err := refreshJWT.SignedString([]byte(h.cfg.JWTSecret))
	if err != nil {
		log.Printf("ERROR: Failed to sign refresh token for UserID %s: %v", userIDStr, err)
		return nil, status.Errorf(codes.Internal, "Gagal memproses login (pembuatan refresh token)")
	}

	log.Printf("Tokens generated successfully for UserID: %s (isNewUser: %t)", userIDStr, isNewUser)
	return &pb.LoginUserResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		IsNewUser:    isNewUser,
	}, nil
}

func (h *UserHandler) generateUniqueUsername(_ context.Context, email string) string {
	var nonAlphanumericRegex = regexp.MustCompile(`[^a-z0-9]+`)
	base := strings.Split(email, "@")[0]
	base = strings.ToLower(base)
	base = nonAlphanumericRegex.ReplaceAllString(base, "")
	if len(base) > 20 {
		base = base[:20]
	}
	if base == "" {
		base = "user"
	}

	username := base

	for i := 0; i < 10; i++ {
		existingUser, err := h.userRepo.FindByUsername(username)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			log.Printf("Warning: DB error checking username uniqueness for %s: %v. Using potentially non-unique.", username, err)
			return username
		}
		if existingUser == nil {
			return username
		}

		username = fmt.Sprintf("%s%d", base, rand.Intn(99999))
		if len(username) > 30 {
			username = username[:30]
		}
	}

	log.Printf("Warning: Could not generate unique username based on %s after multiple attempts. Using timestamp.", base)
	tsSuffix := time.Now().UnixMilli() % 100000
	username = fmt.Sprintf("%s%d", base, tsSuffix)
	if len(username) > 30 {
		username = username[:30]
	}
	return username
}

func hashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	if err != nil {
		return "", fmt.Errorf("gagal hash password: %w", err)
	}
	return string(bytes), nil
}

func checkPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	if err != nil && !errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
		log.Printf("error during password comparison: %v", err)
	}
	return err == nil
}

func (h *UserHandler) RegisterUser(ctx context.Context, req *pb.RegisterUserRequest) (*pb.RegisterUserResponse, error) {
	var err error
	if req.Name == "" || req.Email == "" || req.Password == "" ||
		req.ConfirmPassword == "" || req.Gender == "" || req.ProfilePicture == "" ||
		req.Banner == "" || req.DateOfBirth == "" || req.SecurityQuestion == "" ||
		req.Username == "" {
		return nil, status.Error(codes.InvalidArgument, "Semua field wajib diisi")
	}

	if !validation.ValidateName(req.Name) {
		return nil, status.Error(codes.InvalidArgument, "Nama harus lebih dari 4 karakter dan tidak boleh mengandung angka atau simbol")
	}

	_, err = h.userRepo.FindByUsername(req.Username)
	if err == nil {
		return nil, status.Error(codes.AlreadyExists, "Username sudah digunakan.")
	}

	if !validation.ValidateEmail(req.Email) {
		return nil, status.Error(codes.InvalidArgument, "Format email tidak valid, harap ikuti pola [nama email]@[domain].com")
	}

	_, err = h.userRepo.FindByEmail(req.Email)
	if err == nil {
		return nil, status.Error(codes.AlreadyExists, "Email sudah digunakan.")
	}

	if !validation.ValidatePassword(req.Password) {
		return nil, status.Error(codes.InvalidArgument, "Password minimal 8 karakter dan harus menyertakan setidaknya satu angka, satu huruf besar, dan satu karakter spesial")
	}

	if req.Password != req.ConfirmPassword {
		return nil, status.Error(codes.InvalidArgument, "Password dan Konfirmasi Password harus cocok")
	}

	if !validation.ValidateGender(req.Gender) {
		return nil, status.Error(codes.InvalidArgument, "Gender harus 'male' atau 'female'")
	}

	var dateOfBirth time.Time
	if req.DateOfBirth != "" {
		dateOfBirth, err = time.Parse("2006-01-02", req.DateOfBirth)
		if err != nil {
			return nil, status.Errorf(codes.InvalidArgument, "Format tanggal lahir tidak valid (gunakan YYYY-MM-DD): %v", err)
		}
	}
	if !validation.ValidateAge(dateOfBirth) {
		return nil, status.Error(codes.InvalidArgument, "Anda harus berusia minimal 13 tahun")
	}

	hashedPassword, err := hashPassword(req.Password)
	if err != nil {
		return nil, status.Error(codes.Internal, "Gagal memproses registrasi.")
	}

	user := &domain.User{
		Name:             req.Name,
		Username:         req.Username,
		Email:            req.Email,
		Password:         hashedPassword,
		Gender:           req.Gender,
		ProfilePicture:   req.ProfilePicture,
		Banner:           req.Banner,
		DateOfBirth:      &dateOfBirth,
		IsSubscribe:      req.IsSubscribe,
		SecurityQuestion: req.SecurityQuestion,
		SecurityAnswer:   req.SecurityAnswer,
	}

	if err := h.userRepo.Create(user); err != nil {
		return nil, status.Errorf(codes.Internal, "Gagal menyimpan data pengguna.")
	}
	fmt.Printf("User registered successfully: %s (ID: %s)", user.Username, user.ID.String())

	return &pb.RegisterUserResponse{
		Id: user.ID.String(),
	}, nil
}

func (h *UserHandler) LoginUser(ctx context.Context, req *pb.LoginUserRequest) (*pb.LoginUserResponse, error) {
	log.Printf("LoginUser request received for Email: %s", req.Email)
	if req.GetEmail() == "" || req.GetPassword() == "" {
		return nil, status.Error(codes.InvalidArgument, "Email dan password diperlukan.")
	}

	user, err := h.userRepo.FindByEmail(req.GetEmail())
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			log.Printf("Login attempt failed: User with email %s not found", req.GetEmail())
			return nil, status.Error(codes.Unauthenticated, "Kredensial tidak valid.")
		}
		log.Printf("ERROR: LoginUser - DB error finding email %s: %v", req.GetEmail(), err)
		return nil, status.Error(codes.Internal, "Email tidak ditemukan.")
	}

	if !checkPasswordHash(req.Password, user.Password) {
		log.Printf("Login attempt failed: Invalid password for email %s (UserID: %s)", req.GetEmail(), user.ID.String())
		return nil, status.Error(codes.Unauthenticated, "Kredensial tidak valid.")
	}

	if err := h.checkUserStatus(user); err != nil {
		log.Printf("Login attempt failed for %s: Status check failed: %v", req.GetEmail(), err)
		return nil, err
	}

	tokens, err := h.generateTokens(user)
	if err != nil {
		return nil, err
	}

	fmt.Printf("User %s (ID: %s) logged in successfully via email/password", user.Username, user.ID.String())
	return tokens, nil
}

func (h *UserHandler) LoginOrRegisterGoogleUser(ctx context.Context, req *pb.LoginOrRegisterGoogleUserRequest) (*pb.LoginUserResponse, error) {
	log.Printf("LoginOrRegisterGoogleUser request for GoogleID: %s, Email: %s", req.GoogleId, req.Email)

	if req.GoogleId == "" || req.Email == "" {
		return nil, status.Error(codes.InvalidArgument, "Google ID dan Email diperlukan.")
	}

	user, err := h.userRepo.FindByGoogleID(req.GoogleId)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		log.Printf("ERROR: LoginOrRegisterGoogleUser - finding by GoogleID %s: %v", req.GoogleId, err)
		return nil, status.Errorf(codes.Internal, "Gagal mencari pengguna (DB Error GoogleID).")
	}

	if user != nil {
		log.Printf("User found by Google ID: %s (ID: %s)", user.Username, user.ID.String())
		if err := h.checkUserStatus(user); err != nil {
			log.Printf("Google login attempt failed for %s: Status check failed: %v", user.Email, err)
			return nil, err
		}

		log.Printf("Google User %s (ID: %s) logged in successfully.", user.Username, user.ID.String())
		return h.generateTokens(user)
	}

	log.Printf("User not found by Google ID, checking email: %s", req.Email)
	user, err = h.userRepo.FindByEmail(req.Email)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		log.Printf("ERROR: LoginOrRegisterGoogleUser - finding by Email %s: %v", req.Email, err)
		return nil, status.Errorf(codes.Internal, "Gagal mencari pengguna berdasarkan email.")
	}

	if user != nil {
		log.Printf("User found by Email: %s (ID: %s), Google ID needs linking.", user.Username, user.ID.String())
		if user.GoogleID != nil && *user.GoogleID != "" && *user.GoogleID != req.GoogleId {
			log.Printf("WARN: Email %s already linked to a different Google account (%s). Denying login.", req.Email, *user.GoogleID)
			return nil, status.Error(codes.AlreadyExists, "Email ini sudah terhubung dengan akun Google lain.")
		}

		needsUpdate := false
		if user.GoogleID == nil || *user.GoogleID == "" {
			log.Printf("Linking Google ID %s to existing user %s", req.GoogleId, user.Username)
			gID := req.GoogleId
			user.GoogleID = &gID
			needsUpdate = true
		}
		if !user.IsEmailVerified {
			user.IsEmailVerified = true
			needsUpdate = true
			log.Printf("Marking email verified for user %s during Google link.", user.Username)
		}

		if needsUpdate {
			err = h.userRepo.Update(user)
			if err != nil {
				log.Printf("ERROR: LoginOrRegisterGoogleUser - linking Google ID/verifying email for user %s: %v", user.Username, err)
				return nil, status.Errorf(codes.Internal, "Gagal memperbarui akun pengguna.")
			}
		}

		if err := h.checkUserStatus(user); err != nil {
			log.Printf("Google login attempt failed for %s after linking: Status check failed: %v", user.Email, err)
			return nil, err
		}
		log.Printf("Google User (linked) %s (ID: %s) logged in successfully.", user.Username, user.ID.String())
		return h.generateTokens(user)
	}
	log.Printf("No existing user found. Creating new user via Google for email: %s", req.Email)
	newUser := &domain.User{

		Name:            req.Name,
		Username:        h.generateUniqueUsername(ctx, req.Email),
		Email:           req.Email,
		Password:        "",
		GoogleID:        &req.GoogleId,
		IsEmailVerified: true,
		ProfilePicture:  req.Picture,

		Gender:           "",
		SecurityQuestion: "",
	}
	err = h.userRepo.Create(newUser)
	if err != nil {
		log.Printf("ERROR: LoginOrRegisterGoogleUser - creating new Google user for email %s: %v", req.Email, err)
		return nil, status.Errorf(codes.Internal, "Gagal membuat pengguna baru.")
	}

	log.Printf("New user created via Google: %s (ID: %s)", newUser.Username, newUser.ID.String())

	if err := h.checkUserStatus(newUser); err != nil {
		log.Printf("Google login attempt failed for newly created user %s: Status check failed: %v", newUser.Email, err)
		return nil, err
	}
	tokens, err := h.generateTokensWithNewUserFlag(newUser, true)
	if err != nil {
		return nil, err
	}

	log.Printf("New Google user %s (ID: %s) registered successfully", newUser.Username, newUser.ID.String())
	return tokens, nil
}

func (h *UserHandler) RefreshToken(ctx context.Context, req *pb.RefreshTokenRequest) (*pb.RefreshTokenResponse, error) {
	incomingRefreshToken := req.GetRefreshToken()
	log.Printf("RefreshToken request received.")
	if incomingRefreshToken == "" {
		return nil, status.Error(codes.InvalidArgument, "Refresh token diperlukan.")
	}

	token, err := jwt.ParseWithClaims(incomingRefreshToken, &RefreshTokenClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("metode signing tidak valid: %v", token.Header["alg"])
		}
		if h.cfg.JWTSecret == "" {
			return nil, errors.New("konfigurasi JWT secret bermasalah")
		}
		return []byte(h.cfg.JWTSecret), nil
	})

	if err != nil {
		log.Printf("WARN: RefreshToken - validation failed: %v", err)
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, status.Error(codes.Unauthenticated, "Refresh token sudah kadaluarsa.")
		}
		return nil, status.Error(codes.Unauthenticated, "Refresh token tidak valid.")
	}
	if !token.Valid {
		return nil, status.Error(codes.Unauthenticated, "Refresh token tidak valid (flag).")
	}

	claims, ok := token.Claims.(*RefreshTokenClaims)
	if !ok || claims.UserID == "" {
		log.Printf("ERROR: RefreshToken - invalid claims format or missing UserID")
		return nil, status.Error(codes.Unauthenticated, "Format refresh token tidak valid.")
	}
	userIDStr := claims.UserID

	userUUID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("ERROR: RefreshToken - Failed to parse UserID '%s' from token: %v", userIDStr, err)
		return nil, status.Errorf(codes.Unauthenticated, "Format UserID dalam token tidak valid.")
	}

	user, err := h.userRepo.FindByID(userUUID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			log.Printf("WARN: RefreshToken - User %s not found in DB.", userIDStr)
			return nil, status.Error(codes.Unauthenticated, "Pengguna untuk token ini tidak ditemukan.")
		}
		log.Printf("ERROR: RefreshToken - DB error finding user %s: %v", userIDStr, err)
		return nil, status.Errorf(codes.Internal, "Gagal mencari data pengguna.")
	}

	if err := h.checkUserStatus(user); err != nil {
		log.Printf("WARN: RefreshToken - User %s status check failed: %v", userIDStr, err)
		return nil, status.Errorf(codes.Unauthenticated, "Status akun tidak valid (%s)", err.Error())
	}

	newTokens, err := h.generateTokens(user)
	if err != nil {

		return nil, err
	}

	//

	log.Printf("Token successfully refreshed for UserID: %s", userIDStr)
	return &pb.RefreshTokenResponse{
		AccessToken:  newTokens.AccessToken,
		RefreshToken: newTokens.RefreshToken,
	}, nil
}

func (h *UserHandler) SendVerificationCode(ctx context.Context, req *pb.SendVerificationCodeRequest) (*pb.SendVerificationCodeResponse, error) {
	email := req.GetEmail()
	log.Printf("SendVerificationCode request for Email: %s", email)
	if email == "" {
		return nil, status.Error(codes.InvalidArgument, "Email diperlukan.")
	}
	if h.redisClient == nil {
		fmt.Println("ERROR: SendVerificationCode - Redis client is not available.")
		return nil, status.Error(codes.Internal, "Layanan verifikasi tidak tersedia saat ini.")
	} else {
		fmt.Println("OPT masuk ke redis")
	}

	if err := h.sendVerificationCode(ctx, email); err != nil {
		log.Printf("ERROR: SendVerificationCode - failed for %s: %v", email, err)
		if strings.Contains(err.Error(), "konfigurasi email") || strings.Contains(err.Error(), "layanan email tidak dikonfigurasi") {
			return nil, status.Error(codes.FailedPrecondition, "Layanan pengiriman email tidak dikonfigurasi dengan benar.")
		}
		return nil, status.Errorf(codes.Internal, "Gagal mengirim kode verifikasi.")
	}
	log.Printf("Verification code sending process initiated for %s", email)
	return &pb.SendVerificationCodeResponse{Success: true, Message: "Kode verifikasi telah dikirim (cek email Anda)."}, nil
}

func (h *UserHandler) VerifyCode(ctx context.Context, req *pb.VerifyCodeRequest) (*pb.VerifyCodeResponse, error) {
	email := req.GetEmail()
	submittedCode := req.GetCode()
	log.Printf("VerifyCode request for Email: %s", email)

	if email == "" || submittedCode == "" {
		return nil, status.Error(codes.InvalidArgument, "Email dan kode verifikasi diperlukan.")
	}
	if len(submittedCode) != verificationCodeLength {
		return nil, status.Error(codes.InvalidArgument, "Format kode verifikasi tidak valid.")
	}
	if h.redisClient == nil {
		log.Println("ERROR: VerifyCode - Redis client is not available.")
		return nil, status.Error(codes.Internal, "Layanan verifikasi tidak tersedia saat ini.")
	}

	key := fmt.Sprintf("verification_code:%s", email)
	storedCode, err := h.redisClient.Get(ctx, key).Result()

	if err == redis.Nil {
		log.Printf("WARN: VerifyCode - Code for %s not found or expired in Redis.", email)
		return &pb.VerifyCodeResponse{Success: false, Message: "Kode verifikasi tidak valid atau sudah kadaluarsa."}, nil
	} else if err != nil {
		log.Printf("ERROR: VerifyCode - retrieving code for %s from Redis: %v", email, err)
		return nil, status.Errorf(codes.Internal, "Gagal memeriksa kode verifikasi.")
	}
	fmt.Printf("Redis returned code %s for email %s", storedCode, email)

	if storedCode != submittedCode {
		log.Printf("WARN: VerifyCode - Incorrect code submitted for %s.", email)
		return &pb.VerifyCodeResponse{Success: false, Message: "Kode verifikasi salah."}, nil
	}

	delCmd := h.redisClient.Del(ctx, key)
	if delCmd.Err() != nil {
		log.Printf("WARN: VerifyCode - Failed to delete verification key %s from Redis: %v", key, delCmd.Err())
	} else {
		log.Printf("Verification code key %s deleted from Redis.", key)
	}
	fmt.Println("Hapus OTP dari Redis")

	user, err := h.userRepo.FindByEmail(email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			log.Printf("ERROR: VerifyCode - User %s not found in DB after successful code match?", email)
			return nil, status.Error(codes.NotFound, "Pengguna untuk email ini tidak ditemukan.")
		}
		log.Printf("ERROR: VerifyCode - finding user %s: %v", email, err)
		return nil, status.Errorf(codes.Internal, "Gagal memperbarui status verifikasi (find error).")
	}

	if !user.IsEmailVerified {
		user.IsEmailVerified = true
		err = h.userRepo.Update(user)
		if err != nil {
			log.Printf("ERROR: VerifyCode - updating user %s verification status: %v", email, err)
			return nil, status.Errorf(codes.Internal, "Gagal memperbarui status verifikasi (update error).")
		}
		log.Printf("User %s (ID: %s) email verified successfully.", user.Username, user.ID.String())

		go func(emailAddress string) {
			bgCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			err := h.sendSuccessRegistrationEmail(bgCtx, emailAddress)
			if err != nil {
				log.Printf("WARN: VerifyCode - Failed to send success registration email to %s: %v", emailAddress, err)
			}
		}(user.Email)

	} else {
		log.Printf("User %s email was already verified.", user.Username)
	}

	return &pb.VerifyCodeResponse{
		Success:     true,
		Message:     "Verifikasi email berhasil. Akun Anda aktif.",
		RedirectUrl: h.cfg.Frontend.LoginURL,
	}, nil
}

func (h *UserHandler) sendVerificationCode(ctx context.Context, email string) error {
	if h.redisClient == nil {
		return errors.New("layanan redis tidak tersedia untuk menyimpan kode")
	}
	if h.cfg.Email.SenderEmail == "" || h.cfg.Email.SMTPHost == "" || h.cfg.Email.SMTPPassword == "" {
		log.Printf("WARN: Email sending skipped for %s: Email service not fully configured.", email)
		return errors.New("layanan email tidak dikonfigurasi dengan benar")
	}

	code, _ := h.generateVerificationCode(verificationCodeLength)

	log.Printf("Generated verification code for %s: %s (DO NOT log in production)", email, code)
	key := fmt.Sprintf("verification_code:%s", email)
	err := h.redisClient.Set(ctx, key, code, verificationCodeExpiration).Err()
	if err != nil {
		log.Printf("ERROR: Failed to set verification code in Redis for %s: %v", email, err)
		return fmt.Errorf("gagal menyimpan kode verifikasi: %w", err)
	}
	fmt.Printf("Verification code for %s stored in Redis with %v expiration.", email, verificationCodeExpiration)

	return h.sendVerificationEmail(email, code)
}

func (h *UserHandler) generateVerificationCode(length int) (string, error) {
	const digits = "0123456789"
	code := make([]byte, length)
	for i := range code {
		code[i] = digits[rand.Intn(len(digits))]
	}
	return string(code), nil
}

func (h *UserHandler) sendVerificationEmail(email, code string) error {
	m := gomail.NewMessage()
	m.SetHeader("From", fmt.Sprintf("%s <%s>", h.cfg.Email.SenderName, h.cfg.Email.SenderEmail))
	m.SetHeader("To", email)
	m.SetHeader("Subject", "Kode Verifikasi Akun "+h.cfg.AppName)

	htmlBody := fmt.Sprintf(`
		<!DOCTYPE html>
		<html>
		<head>
			<meta charset="UTF-8">
			<title>Verifikasi Akun</title>
		</head>
		<body style="font-family: Arial, sans-serif; padding: 20px;">
			<h2>Verifikasi Akun</h2>
			<p>Kode verifikasi Anda: <strong>%s</strong></p>
			<p>Kode ini berlaku selama %d menit.</p>
			<p>Atau klik link ini untuk verifikasi: <a href="http://localhost:80/register/verify?code=%s">Verifikasi Akun</a></p>
			<p>Terima kasih,<br>TPA Web.</p>
		</body>
		</html>
	`, code, int(verificationCodeExpiration.Minutes()), code)
	m.SetBody("text/html", htmlBody)

	d := gomail.NewDialer(
		h.cfg.Email.SMTPHost, h.cfg.Email.SMTPPort,
		h.cfg.Email.SMTPUsername, h.cfg.Email.SMTPPassword,
	)

	log.Printf("Attempting to send verification email to %s", email)
	err := d.DialAndSend(m)
	if err != nil {
		log.Printf("ERROR sending verification email to %s: %v", email, err)
		return fmt.Errorf("gagal mengirim email verifikasi: %w", err)
	}
	log.Printf("Verification email successfully queued for %s", email)
	return nil
}
func (h *UserHandler) sendSuccessRegistrationEmail(ctx context.Context, email string) error {
	if h.cfg.Email.SenderEmail == "" || h.cfg.Email.SMTPHost == "" || h.cfg.Email.SMTPPassword == "" {
		log.Printf("WARN: Success email sending skipped for %s: Email service not fully configured.", email)
		return nil
	}

	m := gomail.NewMessage()
	m.SetHeader("From", fmt.Sprintf("%s <%s>", h.cfg.Email.SenderName, h.cfg.Email.SenderEmail))
	m.SetHeader("To", email)
	m.SetHeader("Subject", "Selamat Datang di "+h.cfg.AppName+"!")

	htmlBody := fmt.Sprintf(`
		<!DOCTYPE html>
		<html>
		<head>
			<meta charset="UTF-8">
			<title>Welcome to %s</title>
		</head>
		<body style="font-family: Arial, sans-serif; padding: 20px;">
			<h2>Registration Complete!</h2>
			<p>Your account has been successfully verified.</p>
			<p>You can now <a href="%s">login to your account</a>.</p>
			<p>Thank you for joining %s!</p>
		</body>
		</html>
	`, h.cfg.AppName, h.cfg.Frontend.LoginURL, h.cfg.AppName)
	m.SetBody("text/html", htmlBody)

	d := gomail.NewDialer(
		h.cfg.Email.SMTPHost, h.cfg.Email.SMTPPort,
		h.cfg.Email.SMTPUsername, h.cfg.Email.SMTPPassword,
	)
	log.Printf("Attempting to send success registration email to %s", email)
	errCh := make(chan error, 1)

	go func() {
		errCh <- d.DialAndSend(m)
	}()

	select {
	case <-ctx.Done():
		log.Printf("Sending success registration email to %s canceled: %v", email, ctx.Err())
		return ctx.Err()
	case err := <-errCh:
		if err != nil {
			log.Printf("ERROR sending success registration email to %s: %v", email, err)
			return err
		}
		log.Printf("Success registration email successfully queued for %s", email)
		return nil
	}
}

func (h *UserHandler) sendReportAcceptedEmail(ctx context.Context, reporterEmail, reportedUsername, reason, adminNotes string) error {
	if h.cfg.Email.SenderEmail == "" || h.cfg.Email.SMTPHost == "" || h.cfg.Email.SMTPPassword == "" {
		log.Printf("WARN: Report accepted email sending skipped for %s: Email service not fully configured.", reporterEmail)
		return nil
	}

	m := gomail.NewMessage()
	m.SetHeader("From", fmt.Sprintf("%s <%s>", h.cfg.Email.SenderName, h.cfg.Email.SenderEmail))
	m.SetHeader("To", reporterEmail)
	m.SetHeader("Subject", "Report Update - "+h.cfg.AppName)

	htmlBody := fmt.Sprintf(`
		<!DOCTYPE html>
		<html>
		<head>
			<meta charset="UTF-8">
			<title>Report Update</title>
		</head>
		<body style="font-family: Arial, sans-serif; padding: 20px; background-color: #f5f5f5;">
			<div style="max-width: 600px; margin: 0 auto; background-color: white; padding: 30px; border-radius: 10px; box-shadow: 0 2px 10px rgba(0,0,0,0.1);">
				<div style="text-align: center; margin-bottom: 30px;">
					<h1 style="color: #2563eb; margin: 0;">%s</h1>
					<p style="color: #6b7280; margin: 5px 0 0 0;">Report Status Update</p>
				</div>
				
				<div style="background-color: #dcfce7; border-left: 4px solid #16a34a; padding: 15px; margin-bottom: 20px;">
					<h2 style="color: #16a34a; margin: 0 0 10px 0; font-size: 18px;">✅ Your Report Has Been Accepted</h2>
					<p style="color: #166534; margin: 0;">Thank you for helping us maintain a safe community!</p>
				</div>

				<div style="margin-bottom: 25px;">
					<h3 style="color: #374151; margin: 0 0 15px 0;">Report Details:</h3>
					<div style="background-color: #f9fafb; padding: 15px; border-radius: 8px; border: 1px solid #e5e7eb;">
						<p style="margin: 0 0 10px 0;"><strong>Reported User:</strong> @%s</p>
						<p style="margin: 0 0 10px 0;"><strong>Your Reason:</strong> %s</p>
						%s
					</div>
				</div>

				<div style="background-color: #eff6ff; padding: 15px; border-radius: 8px; margin-bottom: 25px;">
					<h3 style="color: #1d4ed8; margin: 0 0 10px 0;">What happens next?</h3>
					<ul style="color: #1e40af; margin: 0; padding-left: 20px;">
						<li>Appropriate action has been taken against the reported content/user</li>
						<li>Our moderation team will continue to monitor the situation</li>
						<li>You may see changes in the reported content or user's behavior</li>
					</ul>
				</div>

				<div style="text-align: center; padding-top: 20px; border-top: 1px solid #e5e7eb;">
					<p style="color: #6b7280; margin: 0 0 10px 0;">Thank you for helping us keep our community safe!</p>
					<p style="color: #6b7280; margin: 0; font-size: 14px;">- The %s Team</p>
				</div>
			</div>
		</body>
		</html>
	`, h.cfg.AppName, reportedUsername, reason,
		func() string {
			if adminNotes != "" {
				return fmt.Sprintf(`<p style="margin: 0;"><strong>Admin Notes:</strong> %s</p>`, adminNotes)
			}
			return ""
		}(), h.cfg.AppName)

	m.SetBody("text/html", htmlBody)

	d := gomail.NewDialer(
		h.cfg.Email.SMTPHost, h.cfg.Email.SMTPPort,
		h.cfg.Email.SMTPUsername, h.cfg.Email.SMTPPassword,
	)
	log.Printf("Attempting to send report accepted email to %s", reporterEmail)
	errCh := make(chan error, 1)

	go func() {
		errCh <- d.DialAndSend(m)
	}()

	select {
	case <-ctx.Done():
		log.Printf("Sending report accepted email to %s canceled: %v", reporterEmail, ctx.Err())
		return ctx.Err()
	case err := <-errCh:
		if err != nil {
			log.Printf("ERROR sending report accepted email to %s: %v", reporterEmail, err)
			return err
		}
		log.Printf("Report accepted email successfully sent to %s", reporterEmail)
		return nil
	}
}

func (h *UserHandler) FindAccountByEmail(ctx context.Context, req *pb.FindAccountByEmailRequest) (*pb.FindAccountByEmailResponse, error) {
	email := req.GetEmail()
	log.Printf("FindAccountByEmail request for Email: %s", email)
	if email == "" {
		return nil, status.Error(codes.InvalidArgument, "Email diperlukan.")
	}

	user, err := h.userRepo.FindByEmail(email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			log.Printf("FindAccountByEmail: Email %s not found.", email)

			return nil, status.Error(codes.NotFound, "Akun dengan email tersebut tidak ditemukan.")
		}
		log.Printf("ERROR: FindAccountByEmail - finding email %s: %v", email, err)
		return nil, status.Error(codes.Internal, "Gagal mencari akun.")
	}

	if err := h.checkUserStatus(user); err != nil {
		log.Printf("FindAccountByEmail: Status check failed for %s: %v", email, err)
		return nil, err
	}

	log.Printf("FindAccountByEmail: Found user %s, returning security question.", user.Username)
	return &pb.FindAccountByEmailResponse{
		SecurityQuestionText: user.SecurityQuestion,
	}, nil
}

func (h *UserHandler) VerifySecurityAnswer(ctx context.Context, req *pb.VerifySecurityAnswerRequest) (*pb.VerifySecurityAnswerResponse, error) {
	email := req.GetEmail()
	submittedAnswer := req.GetSecurityAnswer()
	log.Printf("VerifySecurityAnswer request for Email: %s", email)

	if email == "" || submittedAnswer == "" {
		return nil, status.Error(codes.InvalidArgument, "Email dan jawaban keamanan diperlukan.")
	}

	user, err := h.userRepo.FindByEmail(email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			log.Printf("VerifySecurityAnswer: Email %s not found.", email)
			return nil, status.Error(codes.NotFound, "Akun tidak ditemukan.")
		}
		log.Printf("ERROR: VerifySecurityAnswer - finding email %s: %v", email, err)
		return nil, status.Error(codes.Internal, "Gagal memverifikasi jawaban (kesalahan database).")
	}

	if err := h.checkUserStatus(user); err != nil {
		log.Printf("VerifySecurityAnswer: Status check failed for %s: %v", email, err)
		return nil, err
	}

	if strings.EqualFold(submittedAnswer, user.SecurityAnswer) {
		log.Printf("VerifySecurityAnswer: Correct answer provided for %s.", email)
		return &pb.VerifySecurityAnswerResponse{Success: true, Message: "Jawaban keamanan benar."}, nil
	} else {
		log.Printf("VerifySecurityAnswer: Incorrect answer provided for %s.", email)
		return &pb.VerifySecurityAnswerResponse{Success: false, Message: "Jawaban keamanan salah."}, nil

	}
}

func (h *UserHandler) ResetForgottenPassword(ctx context.Context, req *pb.ResetForgottenPasswordRequest) (*pb.ResetForgottenPasswordResponse, error) {
	email := req.GetEmail()
	submittedAnswer := req.GetSecurityAnswer()
	newPassword := req.GetNewPassword()
	log.Printf("ResetForgottenPassword request for Email: %s", email)

	if email == "" || submittedAnswer == "" || newPassword == "" {
		return nil, status.Error(codes.InvalidArgument, "Email, jawaban keamanan, dan password baru diperlukan.")
	}

	if len(newPassword) < 8 {
		return nil, status.Error(codes.InvalidArgument, "Password baru minimal 8 karakter.")
	}

	user, err := h.userRepo.FindByEmail(email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			log.Printf("ResetForgottenPassword: Email %s not found.", email)
			return nil, status.Error(codes.NotFound, "Akun tidak ditemukan.")
		}
		log.Printf("ERROR: ResetForgottenPassword - finding email %s: %v", email, err)
		return nil, status.Error(codes.Internal, "Gagal mereset password (kesalahan database).")
	}

	if err := h.checkUserStatus(user); err != nil {
		log.Printf("ResetForgottenPassword: Status check failed for %s: %v", email, err)
		return nil, err
	}

	if !strings.EqualFold(submittedAnswer, user.SecurityAnswer) {
		log.Printf("ResetForgottenPassword: Incorrect security answer provided during reset attempt for %s.", email)

		return nil, status.Error(codes.Unauthenticated, "Verifikasi jawaban keamanan gagal.")
	}

	if user.Password != "" {
		if checkPasswordHash(newPassword, user.Password) {
			log.Printf("ResetForgottenPassword: New password is the same as the old one for %s.", email)
			return nil, status.Error(codes.InvalidArgument, "Password baru tidak boleh sama dengan password lama.")
		}
	}

	newHashedPassword, err := hashPassword(newPassword)
	if err != nil {
		log.Printf("ERROR: ResetForgottenPassword - hashing new password for %s: %v", email, err)
		return nil, status.Error(codes.Internal, "Gagal memproses password baru.")
	}

	user.Password = newHashedPassword
	err = h.userRepo.Update(user)
	if err != nil {
		log.Printf("ERROR: ResetForgottenPassword - updating password for %s: %v", email, err)
		return nil, status.Error(codes.Internal, "Gagal menyimpan password baru.")
	}

	log.Printf("ResetForgottenPassword: Password successfully reset for user %s (ID: %s).", user.Username, user.ID.String())
	return &pb.ResetForgottenPasswordResponse{Success: true, Message: "Password berhasil direset."}, nil
}

func (h *UserHandler) GetMe(ctx context.Context, req *pb.GetMeRequest) (*pb.GetMeResponse, error) {

	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		log.Println("ERROR: GetMe - Failed to get metadata from context")
		return nil, status.Error(codes.Unauthenticated, "Metadata otentikasi tidak ditemukan.")
	}

	userIDValues := md.Get("user_id")
	if len(userIDValues) == 0 {
		log.Println("ERROR: GetMe - 'user_id' not found in metadata")
		return nil, status.Error(codes.Unauthenticated, "Informasi pengguna tidak ditemukan di request.")
	}
	userIDStr := userIDValues[0]
	log.Printf("GetMe request received for UserID from metadata: %s", userIDStr)

	userUUID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("ERROR: GetMe - Invalid UserID format '%s': %v", userIDStr, err)
		return nil, status.Error(codes.Unauthenticated, "Format UserID tidak valid.")
	}
	log.Printf("UserID parsed from metadata: %s", userUUID.String())

	user, err := h.userRepo.FindByID(userUUID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			log.Printf("ERROR: GetMe - User %s not found in DB (token valid but user deleted?)", userIDStr)
			return nil, status.Error(codes.NotFound, "Pengguna tidak ditemukan.")
		}
		log.Printf("ERROR: GetMe - DB error finding user %s: %v", userIDStr, err)
		return nil, status.Error(codes.Internal, "Gagal mengambil data pengguna.")
	}

	if err := h.checkUserStatus(user); err != nil {
		log.Printf("GetMe: Status check failed for UserID %s: %v", userIDStr, err)

		return nil, err
	}

	userInfo := &pb.UserProfileInfo{
		Id:       user.ID.String(),
		Name:     user.Name,
		Username: user.Username,
		Email:    user.Email,
		Gender:   user.Gender,
		DateOfBirth: func() string {
			if user.DateOfBirth != nil {
				return user.DateOfBirth.Format("2006-01-02")
			}
			return ""
		}(),
		Bio:            user.Bio,
		ProfilePicture: user.ProfilePicture,
		Banner:         user.Banner,
		CreatedAt:      timestamppb.New(user.CreatedAt),
		IsVerified:     user.IsVerified,
		IsPrivate:      user.IsPrivate,
		IsAdmin:        user.IsAdmin,
	}

	log.Printf("GetMe successfully retrieved data for UserID: %s", userIDStr)
	return &pb.GetMeResponse{User: userInfo}, nil
}

func (h *UserHandler) GetUserByUsername(ctx context.Context, req *pb.GetUserByUsernameRequest) (*pb.GetUserByUsernameResponse, error) {
	log.Printf("GetUserByUsername: Fetching profile for username: %s", req.Username)

	if req.Username == "" {
		return nil, status.Error(codes.InvalidArgument, "Username is required")
	}

	// Find user by username
	user, err := h.userRepo.FindByUsername(req.Username)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			log.Printf("GetUserByUsername: User %s not found", req.Username)
			return nil, status.Error(codes.NotFound, "User not found")
		}
		log.Printf("ERROR: GetUserByUsername - DB error finding user %s: %v", req.Username, err)
		return nil, status.Error(codes.Internal, "Failed to fetch user profile")
	}

	// Check user status (banned, etc.)
	if err := h.checkUserStatus(user); err != nil {
		log.Printf("GetUserByUsername: Status check failed for username %s: %v", req.Username, err)
		return nil, err
	}

	// Build user profile response
	userProfile := &pb.UserProfileInfo{
		Id:       user.ID.String(),
		Name:     user.Name,
		Username: user.Username,
		Email:    user.Email,
		Gender:   user.Gender,
		DateOfBirth: func() string {
			if user.DateOfBirth != nil {
				return user.DateOfBirth.Format("2006-01-02")
			}
			return ""
		}(),
		Bio:            user.Bio,
		ProfilePicture: user.ProfilePicture,
		Banner:         user.Banner,
		CreatedAt:      timestamppb.New(user.CreatedAt),
		IsVerified:     user.IsVerified,
		IsPrivate:      user.IsPrivate,
		IsAdmin:        user.IsAdmin,
	}

	log.Printf("GetUserByUsername: Successfully retrieved profile for username: %s", req.Username)
	return &pb.GetUserByUsernameResponse{Profile: userProfile}, nil
}

func (h *UserHandler) GetUsersBatch(ctx context.Context, req *pb.GetUsersBatchRequest) (*pb.GetUsersBatchResponse, error) {
	rpcName := "GetUsersBatch"
	log.Printf("[%s] Received request for %d UserIDs", rpcName, len(req.UserIds))
	if len(req.UserIds) == 0 {
		return &pb.GetUsersBatchResponse{}, nil
	}

	userUUIDs := make([]uuid.UUID, 0, len(req.UserIds))
	for _, idStr := range req.UserIds {
		if id, err := uuid.Parse(idStr); err == nil {
			userUUIDs = append(userUUIDs, id)
		}
	}
	if len(userUUIDs) == 0 {
		return &pb.GetUsersBatchResponse{}, nil
	}

	users, err := h.userRepo.FindUsersByIDs(userUUIDs)
	if err != nil {
		log.Printf("ERROR [%s] Repo failed: %v", rpcName, err)
		return nil, status.Error(codes.Internal, "Failed to get batch users.")
	}
	usersProto := make([]*pb.UserInfo, len(users))
	for i, user := range users {
		usersProto[i] = &pb.UserInfo{
			Id:       user.ID.String(),
			Name:     user.Name,
			Username: user.Username,
			Email:    user.Email,
			Gender:   user.Gender,
			DateOfBirth: func() string {
				if user.DateOfBirth != nil {
					return user.DateOfBirth.Format("2006-01-02")
				}
				return ""
			}(),
			Bio:            user.Bio,
			ProfilePicture: user.ProfilePicture,
			Banner:         user.Banner,
			CreatedAt:      timestamppb.New(user.CreatedAt),
			IsVerified:     user.IsVerified,
			IsPrivate:      user.IsPrivate,
			IsAdmin:        user.IsAdmin,
			FollowerCount:  user.FollowerCount,
		}
	}

	return &pb.GetUsersBatchResponse{Users: usersProto}, nil
}

func (h *UserHandler) GetFollowingList(ctx context.Context, req *pb.UserRequest) (*pb.UserListResponse, error) {
	rpcName := "GetFollowingList"
	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "Invalid UserID.")
	}
	followingIDs, err := h.followRepo.FindFollowingIDs(userID)
	if err != nil {
		log.Printf("ERROR [%s] Repo failed: %v", rpcName, err)
		return nil, status.Error(codes.Internal, "Failed get following list.")
	}
	followingIDStrings := make([]string, len(followingIDs))
	for i, id := range followingIDs {
		followingIDStrings[i] = id.String()
	}
	return &pb.UserListResponse{UserIds: followingIDStrings}, nil
}

func (h *UserHandler) GetTopUsersFollowers(ctx context.Context, req *pb.GetTopUsersFollowerRequest) (*pb.GetTopUsersFollowerResponse, error) {
	limit, err := strconv.Atoi(req.Limit)
	if err != nil || limit <= 0 {
		limit = 3
	}

	users, err := h.userRepo.GetTopUsersFollowers(limit)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to fetch top users: %v", err)
	}

	userInfos := make([]*pb.UserInfo, len(users))
	for i, user := range users {
		userInfos[i] = &pb.UserInfo{
			Id:             user.ID.String(),
			Name:           user.Name,
			Username:       user.Username,
			ProfilePicture: user.ProfilePicture,
			IsVerified:     user.IsVerified,
			FollowerCount:  user.FollowerCount,
		}
	}

	return &pb.GetTopUsersFollowerResponse{
		Users: userInfos,
	}, nil
}

func (h *UserHandler) RequestPremiumVerification(ctx context.Context, req *pb.RequestPremiumVerificationRequest) (*pb.RequestPremiumVerificationResponse, error) {
	rpcName := "RequestPremiumVerification"
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		log.Printf("ERROR [%s]: Failed to get metadata from context", rpcName)
		return nil, status.Error(codes.Unauthenticated, "Metadata otentikasi tidak ditemukan.")
	}

	userIDValues := md.Get("user_id")
	if len(userIDValues) == 0 {
		log.Printf("ERROR [%s]: 'user_id' not found in metadata", rpcName)
		return nil, status.Error(codes.Unauthenticated, "Informasi pengguna tidak ditemukan di request.")
	}
	userIDStr := userIDValues[0]
	userUUID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("ERROR [%s]: Invalid UserID format '%s': %v", rpcName, userIDStr, err)
		return nil, status.Error(codes.Unauthenticated, "Format UserID tidak valid.")
	}

	log.Printf("[%s] Request received for UserID: %s", rpcName, userIDStr)

	if req.GetNationalIdentityNumber() == "" || req.GetReason() == "" || req.GetFacePictureUrl() == "" {
		return nil, status.Error(codes.InvalidArgument, "NIK, alasan, dan URL foto wajah diperlukan.")
	}

	existingPending, err := h.premiumRequestRepo.FindByUserIDAndStatus(userUUID, domain.StatusPendingReview)
	if err != nil {
		log.Printf("ERROR [%s]: Checking existing pending request for UserID %s: %v", rpcName, userIDStr, err)
		return nil, status.Error(codes.Internal, "Gagal memproses permintaan (cek pending).")
	}
	if existingPending != nil {
		log.Printf("WARN [%s]: UserID %s already has a pending verification request (ID: %s)", rpcName, userIDStr, existingPending.ID)
		return &pb.RequestPremiumVerificationResponse{
			Success: false,
			Message: "Anda sudah memiliki permintaan verifikasi yang sedang ditinjau.",
		}, nil
	}

	existingApproved, err := h.premiumRequestRepo.FindByUserIDAndStatus(userUUID, domain.StatusApproved)
	if err != nil {
		log.Printf("ERROR [%s]: Checking existing approved request for UserID %s: %v", rpcName, userIDStr, err)
		return nil, status.Error(codes.Internal, "Gagal memproses permintaan (cek approved).")
	}
	if existingApproved != nil {

		user, errUser := h.userRepo.FindByID(userUUID)
		if errUser != nil && !errors.Is(errUser, gorm.ErrRecordNotFound) {
			log.Printf("ERROR [%s]: Finding user %s for IsVerified check: %v", rpcName, userIDStr, errUser)

		}
		if user != nil && user.IsVerified {
			log.Printf("WARN [%s]: UserID %s is already verified.", rpcName, userIDStr)
			return &pb.RequestPremiumVerificationResponse{
				Success: false,
				Message: "Akun Anda sudah terverifikasi.",
			}, nil
		}
	}

	if h.cfg.NIKEncryptionKey == "" {
		log.Printf("ERROR [%s]: NIK_ENCRYPTION_KEY is not configured. Cannot encrypt NIK.", rpcName)
		return nil, status.Error(codes.Internal, "Konfigurasi keamanan server bermasalah.")
	}
	encryptedNIK, err := utils.Encrypt([]byte(req.GetNationalIdentityNumber()), []byte(h.cfg.NIKEncryptionKey))
	if err != nil {
		log.Printf("ERROR [%s]: Failed to encrypt NIK for UserID %s: %v", rpcName, userIDStr, err)
		return nil, status.Error(codes.Internal, "Gagal memproses data keamanan.")
	}

	premiumRequest := &domain.PremiumVerificationRequest{
		UserID:                          userUUID,
		NationalIdentityNumberEncrypted: []byte(encryptedNIK),
		Reason:                          req.GetReason(),
		FacePictureURL:                  req.GetFacePictureUrl(),
		Status:                          domain.StatusPendingReview,
	}

	if err := h.premiumRequestRepo.Create(premiumRequest); err != nil {
		log.Printf("ERROR [%s]: Failed to save premium verification request for UserID %s: %v", rpcName, userIDStr, err)
		return nil, status.Error(codes.Internal, "Gagal menyimpan permintaan verifikasi.")
	}

	log.Printf("[%s] Premium verification request ID %s created successfully for UserID %s", rpcName, premiumRequest.ID.String(), userIDStr)
	return &pb.RequestPremiumVerificationResponse{
		Success:   true,
		Message:   "Permintaan verifikasi Anda telah berhasil dikirim dan akan ditinjau oleh Admin.",
		RequestId: premiumRequest.ID.String(),
	}, nil
}

func (h *UserHandler) AdminGetUsers(ctx context.Context, req *pb.AdminGetUsersRequest) (*pb.AdminGetUsersResponse, error) {
	log.Printf("[AdminGetUsers] Getting users list - page: %d, limit: %d, search: %s", req.Page, req.Limit, req.Search)

	page := int(req.Page)
	if page <= 0 {
		page = 1
	}

	limit := int(req.Limit)
	if limit <= 0 || limit > 100 {
		limit = 10
	}

	// Use repository's List method instead of GetDB()
	users, total, err := h.userRepo.List(page, limit, req.Search)
	if err != nil {
		log.Printf("ERROR [AdminGetUsers] Failed to retrieve users: %v", err)
		return nil, status.Errorf(codes.Internal, "Failed to retrieve users")
	}

	// Convert to protobuf format
	var pbUsers []*pb.AdminUserInfo
	for _, user := range users {
		pbUser := &pb.AdminUserInfo{
			Id:             user.ID.String(),
			Name:           user.Name,
			Username:       user.Username,
			Email:          user.Email,
			IsVerified:     user.IsVerified,
			IsAdmin:        user.IsAdmin,
			IsBanned:       user.IsBanned,
			ProfilePicture: user.ProfilePicture,
			CreatedAt:      timestamppb.New(user.CreatedAt),
			FollowerCount:  int32(user.FollowerCount),
			FollowingCount: int32(user.FollowingCount),
		}
		pbUsers = append(pbUsers, pbUser)
	}

	log.Printf("[AdminGetUsers] Successfully retrieved %d users out of %d total", len(pbUsers), total)
	return &pb.AdminGetUsersResponse{
		Users:      pbUsers,
		TotalCount: total,
	}, nil
}

// AdminBanUser bans a user
func (h *UserHandler) AdminBanUser(ctx context.Context, req *pb.AdminBanUserRequest) (*pb.AdminBanUserResponse, error) {
	log.Printf("[AdminBanUser] Admin %s attempting to ban user %s with reason: %s", req.AdminId, req.TargetUserId, req.Reason)

	// Validate admin ID
	adminID, err := uuid.Parse(req.AdminId)
	if err != nil {
		log.Printf("ERROR [AdminBanUser] Invalid admin ID: %v", err)
		return nil, status.Errorf(codes.InvalidArgument, "Invalid admin ID")
	}

	// Validate target user ID
	targetUserID, err := uuid.Parse(req.TargetUserId)
	if err != nil {
		log.Printf("ERROR [AdminBanUser] Invalid target user ID: %v", err)
		return nil, status.Errorf(codes.InvalidArgument, "Invalid target user ID")
	}

	// Check if admin exists and is admin
	admin, err := h.userRepo.FindByID(adminID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, status.Errorf(codes.NotFound, "Admin not found")
		}
		log.Printf("ERROR [AdminBanUser] Error finding admin: %v", err)
		return nil, status.Errorf(codes.Internal, "Error finding admin")
	}

	if !admin.IsAdmin {
		log.Printf("ERROR [AdminBanUser] User %s is not an admin", req.AdminId)
		return nil, status.Errorf(codes.PermissionDenied, "User is not an admin")
	}

	// Check if target user exists
	targetUser, err := h.userRepo.FindByID(targetUserID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, status.Errorf(codes.NotFound, "Target user not found")
		}
		log.Printf("ERROR [AdminBanUser] Error finding target user: %v", err)
		return nil, status.Errorf(codes.Internal, "Error finding target user")
	}

	// Check if user is already banned
	if targetUser.IsBanned {
		return &pb.AdminBanUserResponse{
			Success: false,
			Message: "User is already banned",
		}, nil
	}

	// Check if trying to ban another admin
	if targetUser.IsAdmin {
		log.Printf("ERROR [AdminBanUser] Cannot ban another admin")
		return nil, status.Errorf(codes.PermissionDenied, "Cannot ban another admin")
	}

	// Ban the user
	targetUser.IsBanned = true
	err = h.userRepo.Update(targetUser)
	if err != nil {
		log.Printf("ERROR [AdminBanUser] Failed to ban user: %v", err)
		return nil, status.Errorf(codes.Internal, "Failed to ban user")
	}

	log.Printf("[AdminBanUser] Successfully banned user %s by admin %s", req.TargetUserId, req.AdminId)
	return &pb.AdminBanUserResponse{
		Success: true,
		Message: fmt.Sprintf("User %s has been successfully banned", targetUser.Username),
	}, nil
}

// AdminUnbanUser unbans a user
func (h *UserHandler) AdminUnbanUser(ctx context.Context, req *pb.AdminUnbanUserRequest) (*pb.AdminUnbanUserResponse, error) {
	log.Printf("[AdminUnbanUser] Admin %s attempting to unban user %s", req.AdminId, req.TargetUserId)

	// Validate admin ID
	adminID, err := uuid.Parse(req.AdminId)
	if err != nil {
		log.Printf("ERROR [AdminUnbanUser] Invalid admin ID: %v", err)
		return nil, status.Errorf(codes.InvalidArgument, "Invalid admin ID")
	}

	// Validate target user ID
	targetUserID, err := uuid.Parse(req.TargetUserId)
	if err != nil {
		log.Printf("ERROR [AdminUnbanUser] Invalid target user ID: %v", err)
		return nil, status.Errorf(codes.InvalidArgument, "Invalid target user ID")
	}

	// Check if admin exists and is admin
	admin, err := h.userRepo.FindByID(adminID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, status.Errorf(codes.NotFound, "Admin not found")
		}
		log.Printf("ERROR [AdminUnbanUser] Error finding admin: %v", err)
		return nil, status.Errorf(codes.Internal, "Error finding admin")
	}

	if !admin.IsAdmin {
		log.Printf("ERROR [AdminUnbanUser] User %s is not an admin", req.AdminId)
		return nil, status.Errorf(codes.PermissionDenied, "User is not an admin")
	}

	// Check if target user exists
	targetUser, err := h.userRepo.FindByID(targetUserID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, status.Errorf(codes.NotFound, "Target user not found")
		}
		log.Printf("ERROR [AdminUnbanUser] Error finding target user: %v", err)
		return nil, status.Errorf(codes.Internal, "Error finding target user")
	}

	// Check if user is not banned
	if !targetUser.IsBanned {
		return &pb.AdminUnbanUserResponse{
			Success: false,
			Message: "User is not banned",
		}, nil
	}

	// Unban the user
	targetUser.IsBanned = false
	err = h.userRepo.Update(targetUser)
	if err != nil {
		log.Printf("ERROR [AdminUnbanUser] Failed to unban user: %v", err)
		return nil, status.Errorf(codes.Internal, "Failed to unban user")
	}

	log.Printf("[AdminUnbanUser] Successfully unbanned user %s by admin %s", req.TargetUserId, req.AdminId)
	return &pb.AdminUnbanUserResponse{
		Success: true,
		Message: fmt.Sprintf("User %s has been successfully unbanned", targetUser.Username),
	}, nil
}

// AdminPromoteUser promotes a user to admin
func (h *UserHandler) AdminPromoteUser(ctx context.Context, req *pb.AdminPromoteUserRequest) (*pb.AdminPromoteUserResponse, error) {
	log.Printf("[AdminPromoteUser] Admin %s attempting to promote user %s", req.AdminId, req.TargetUserId)

	// Validate admin ID
	adminID, err := uuid.Parse(req.AdminId)
	if err != nil {
		log.Printf("ERROR [AdminPromoteUser] Invalid admin ID: %v", err)
		return nil, status.Errorf(codes.InvalidArgument, "Invalid admin ID")
	}

	// Validate target user ID
	targetUserID, err := uuid.Parse(req.TargetUserId)
	if err != nil {
		log.Printf("ERROR [AdminPromoteUser] Invalid target user ID: %v", err)
		return nil, status.Errorf(codes.InvalidArgument, "Invalid target user ID")
	}

	// Check if admin exists and is admin
	admin, err := h.userRepo.FindByID(adminID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, status.Errorf(codes.NotFound, "Admin not found")
		}
		log.Printf("ERROR [AdminPromoteUser] Error finding admin: %v", err)
		return nil, status.Errorf(codes.Internal, "Error finding admin")
	}

	if !admin.IsAdmin {
		log.Printf("ERROR [AdminPromoteUser] User %s is not an admin", req.AdminId)
		return nil, status.Errorf(codes.PermissionDenied, "User is not an admin")
	}

	// Check if target user exists
	targetUser, err := h.userRepo.FindByID(targetUserID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, status.Errorf(codes.NotFound, "Target user not found")
		}
		log.Printf("ERROR [AdminPromoteUser] Error finding target user: %v", err)
		return nil, status.Errorf(codes.Internal, "Error finding target user")
	}

	// Check if user is already admin
	if targetUser.IsAdmin {
		return &pb.AdminPromoteUserResponse{
			Success: false,
			Message: "User is already an admin",
		}, nil
	}

	// Promote the user
	targetUser.IsAdmin = true
	err = h.userRepo.Update(targetUser)
	if err != nil {
		log.Printf("ERROR [AdminPromoteUser] Failed to promote user: %v", err)
		return nil, status.Errorf(codes.Internal, "Failed to promote user")
	}

	log.Printf("[AdminPromoteUser] Successfully promoted user %s by admin %s", req.TargetUserId, req.AdminId)
	return &pb.AdminPromoteUserResponse{
		Success: true,
		Message: fmt.Sprintf("User %s has been successfully promoted to admin", targetUser.Username),
	}, nil
}

// AdminGetPremiumRequests gets all premium requests for admin review
func (h *UserHandler) AdminGetPremiumRequests(ctx context.Context, req *pb.AdminGetPremiumRequestsRequest) (*pb.AdminGetPremiumRequestsResponse, error) {
	log.Printf("[AdminGetPremiumRequests] Getting premium requests - page: %d, limit: %d, status: %s", req.Page, req.Limit, req.Status)

	page := int(req.Page)
	if page <= 0 {
		page = 1
	}

	limit := int(req.Limit)
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	var requests []*domain.PremiumVerificationRequest
	var total int64
	var err error

	if req.Status != "" {
		status := domain.PremiumVerificationStatus(req.Status)
		requests, total, err = h.premiumRequestRepo.ListByStatus(status, page, limit)
	} else {
		requests, total, err = h.premiumRequestRepo.ListAll(page, limit)
	}

	if err != nil {
		log.Printf("ERROR [AdminGetPremiumRequests] Failed to retrieve requests: %v", err)
		return nil, status.Errorf(codes.Internal, "Failed to retrieve premium requests")
	}

	// Convert to protobuf format
	var pbRequests []*pb.PremiumRequestInfo
	for _, request := range requests {
		pbRequest := &pb.PremiumRequestInfo{
			Id:                     request.ID.String(),
			NationalIdentityNumber: "", // Don't expose encrypted data
			Reason:                 request.Reason,
			FacePictureUrl:         request.FacePictureURL,
			Status:                 string(request.Status),
			AdminNotes:             "", // Field removed from domain
			RequestedAt:            timestamppb.New(request.RequestedAt),
		}

		// Add user info
		if request.User.ID != uuid.Nil {
			pbRequest.User = &pb.UserInfo{
				Id:       request.User.ID.String(),
				Name:     request.User.Name,
				Username: request.User.Username,
				Email:    request.User.Email,
			}
		}

		// Reviewer field removed from domain - leave as nil

		if request.ReviewedAt != nil {
			pbRequest.ReviewedAt = timestamppb.New(*request.ReviewedAt)
		}

		pbRequests = append(pbRequests, pbRequest)
	}

	log.Printf("[AdminGetPremiumRequests] Successfully retrieved %d requests out of %d total", len(pbRequests), total)
	return &pb.AdminGetPremiumRequestsResponse{
		Requests:   pbRequests,
		TotalCount: int64(total),
	}, nil
}

// AdminUpdatePremiumRequestStatus updates the status of a premium request
func (h *UserHandler) AdminUpdatePremiumRequestStatus(ctx context.Context, req *pb.AdminUpdatePremiumRequestStatusRequest) (*pb.AdminUpdatePremiumRequestStatusResponse, error) {
	log.Printf("[AdminUpdatePremiumRequestStatus] Admin %s updating request %s to status %s", req.AdminId, req.RequestId, req.Status)

	// Validate admin ID
	adminID, err := uuid.Parse(req.AdminId)
	if err != nil {
		log.Printf("ERROR [AdminUpdatePremiumRequestStatus] Invalid admin ID: %v", err)
		return nil, status.Errorf(codes.InvalidArgument, "Invalid admin ID")
	}

	// Validate request ID
	requestID, err := uuid.Parse(req.RequestId)
	if err != nil {
		log.Printf("ERROR [AdminUpdatePremiumRequestStatus] Invalid request ID: %v", err)
		return nil, status.Errorf(codes.InvalidArgument, "Invalid request ID")
	}

	// Check if admin exists and is admin
	admin, err := h.userRepo.FindByID(adminID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, status.Errorf(codes.NotFound, "Admin not found")
		}
		log.Printf("ERROR [AdminUpdatePremiumRequestStatus] Error finding admin: %v", err)
		return nil, status.Errorf(codes.Internal, "Error finding admin")
	}

	if !admin.IsAdmin {
		log.Printf("ERROR [AdminUpdatePremiumRequestStatus] User %s is not an admin", req.AdminId)
		return nil, status.Errorf(codes.PermissionDenied, "User is not an admin")
	}

	// Validate status
	newStatus := domain.PremiumVerificationStatus(req.Status)
	if newStatus != domain.StatusApproved && newStatus != domain.StatusRejected {
		return nil, status.Errorf(codes.InvalidArgument, "Invalid status. Must be 'approved' or 'rejected'")
	}

	// Get the request
	premiumRequest, err := h.premiumRequestRepo.FindByID(requestID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, status.Errorf(codes.NotFound, "Premium request not found")
		}
		log.Printf("ERROR [AdminUpdatePremiumRequestStatus] Error finding request: %v", err)
		return nil, status.Errorf(codes.Internal, "Error finding premium request")
	}

	// Check if already processed
	if premiumRequest.Status == domain.StatusApproved || premiumRequest.Status == domain.StatusRejected {
		return &pb.AdminUpdatePremiumRequestStatusResponse{
			Success: false,
			Message: "Request has already been processed",
		}, nil
	}

	// Process the verification
	shouldUserBeVerified := newStatus == domain.StatusApproved
	err = h.premiumRequestRepo.ProcessVerification(
		requestID,
		adminID,
		newStatus,
		req.Reason, // Admin notes
		shouldUserBeVerified,
	)

	if err != nil {
		log.Printf("ERROR [AdminUpdatePremiumRequestStatus] Failed to process verification: %v", err)
		return nil, status.Errorf(codes.Internal, "Failed to process verification")
	}

	// Send email notification
	go h.sendPremiumRequestDecisionEmail(ctx, premiumRequest.User.Email, premiumRequest.User.Name, newStatus, req.Reason)

	message := fmt.Sprintf("Premium request has been %s", string(newStatus))
	log.Printf("[AdminUpdatePremiumRequestStatus] Successfully %s request %s by admin %s", string(newStatus), req.RequestId, req.AdminId)

	return &pb.AdminUpdatePremiumRequestStatusResponse{
		Success: true,
		Message: message,
	}, nil
}

// AdminGetReports gets all reports for admin review
func (h *UserHandler) AdminGetReports(ctx context.Context, req *pb.AdminGetReportsRequest) (*pb.AdminGetReportsResponse, error) {
	log.Printf("[AdminGetReports] Getting reports - page: %d, limit: %d, status: %s", req.Page, req.Limit, req.Status)

	page := int(req.Page)
	if page <= 0 {
		page = 1
	}

	limit := int(req.Limit)
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	var reports []*domain.UserReport
	var total int64
	var err error

	if req.Status != "" {
		reportStatus := domain.ReportStatus(req.Status)
		reports, total, err = h.reportRepo.GetReportsByStatus(reportStatus, page, limit)
	} else {
		reports, total, err = h.reportRepo.GetAllReports(page, limit)
	}

	if err != nil {
		log.Printf("ERROR [AdminGetReports] Failed to retrieve reports: %v", err)
		return nil, status.Errorf(codes.Internal, "Failed to retrieve reports")
	}

	// Convert to protobuf format
	var pbReports []*pb.ReportInfo
	for _, report := range reports {
		pbReport := &pb.ReportInfo{
			Id:         report.ID.String(),
			Reason:     report.Reason,
			Status:     string(report.Status),
			AdminNotes: report.AdminNotes,
			CreatedAt:  timestamppb.New(report.CreatedAt),
		}

		// Add reporter info
		pbReport.Reporter = &pb.UserInfo{
			Id:       report.Reporter.ID.String(),
			Name:     report.Reporter.Name,
			Username: report.Reporter.Username,
			Email:    report.Reporter.Email,
		}

		// Add reported user info
		pbReport.ReportedUser = &pb.UserInfo{
			Id:       report.ReportedUser.ID.String(),
			Name:     report.ReportedUser.Name,
			Username: report.ReportedUser.Username,
			Email:    report.ReportedUser.Email,
		}

		// Add reviewer info if exists
		if report.Reviewer != nil {
			pbReport.Reviewer = &pb.UserInfo{
				Id:       report.Reviewer.ID.String(),
				Name:     report.Reviewer.Name,
				Username: report.Reviewer.Username,
				Email:    report.Reviewer.Email,
			}
		}

		if report.ResolvedAt != nil {
			pbReport.ResolvedAt = timestamppb.New(*report.ResolvedAt)
		}

		pbReports = append(pbReports, pbReport)
	}

	log.Printf("[AdminGetReports] Successfully retrieved %d reports out of %d total", len(pbReports), total)
	return &pb.AdminGetReportsResponse{
		Reports:    pbReports,
		TotalCount: int64(total),
	}, nil
}

// UpdateReportStatus updates the status of a report (admin only)
func (h *UserHandler) UpdateReportStatus(ctx context.Context, req *pb.UpdateReportStatusRequest) (*pb.UpdateReportStatusResponse, error) {
	log.Printf("[UpdateReportStatus] Admin %s updating report %s to status %s", req.AdminId, req.ReportId, req.Status)

	// Parse admin ID
	adminID, err := uuid.Parse(req.AdminId)
	if err != nil {
		log.Printf("ERROR [UpdateReportStatus] Invalid admin ID: %v", err)
		return &pb.UpdateReportStatusResponse{
			Success: false,
			Message: "Invalid admin ID",
		}, nil
	}

	// Parse report ID
	reportID, err := uuid.Parse(req.ReportId)
	if err != nil {
		log.Printf("ERROR [UpdateReportStatus] Invalid report ID: %v", err)
		return &pb.UpdateReportStatusResponse{
			Success: false,
			Message: "Invalid report ID",
		}, nil
	}

	// Validate status
	var reportStatus domain.ReportStatus
	switch req.Status {
	case "pending":
		reportStatus = domain.ReportStatusPending
	case "reviewed":
		reportStatus = domain.ReportStatusReviewed
	case "dismissed":
		reportStatus = domain.ReportStatusDismissed
	case "actioned":
		reportStatus = domain.ReportStatusActioned
	default:
		log.Printf("ERROR [UpdateReportStatus] Invalid status: %s", req.Status)
		return &pb.UpdateReportStatusResponse{
			Success: false,
			Message: "Invalid status. Must be one of: pending, reviewed, dismissed, actioned",
		}, nil
	}

	// Update report status
	err = h.reportRepo.UpdateReportStatus(reportID, reportStatus, adminID, req.AdminNotes)
	if err != nil {
		log.Printf("ERROR [UpdateReportStatus] Failed to update report status: %v", err)
		return &pb.UpdateReportStatusResponse{
			Success: false,
			Message: "Failed to update report status",
		}, nil
	}

	// If report is accepted (actioned), automatically ban the reported user and send email
	if reportStatus == domain.ReportStatusActioned {
		// Get report details to find reported user and reporter
		report, err := h.reportRepo.GetReportByID(reportID)
		if err != nil {
			log.Printf("ERROR [UpdateReportStatus] Failed to get report details: %v", err)
		} else {
			// Ban the reported user
			if report.ReportedID != uuid.Nil {
				targetUser, err := h.userRepo.FindByID(report.ReportedID)
				if err != nil {
					log.Printf("ERROR [UpdateReportStatus] Failed to find target user: %v", err)
				} else if !targetUser.IsAdmin { // Don't ban admins
					targetUser.IsBanned = true
					err = h.userRepo.Update(targetUser)
					if err != nil {
						log.Printf("ERROR [UpdateReportStatus] Failed to ban reported user: %v", err)
					} else {
						log.Printf("[UpdateReportStatus] Successfully banned reported user %s", targetUser.Username)
					}
				}
			}

			// Send email notification to reporter
			if report.ReporterID != uuid.Nil {
				reporter, err := h.userRepo.FindByID(report.ReporterID)
				if err != nil {
					log.Printf("ERROR [UpdateReportStatus] Failed to find reporter: %v", err)
				} else {
					// Get reported user details for email
					reportedUser, _ := h.userRepo.FindByID(report.ReportedID)
					reportedUsername := "Unknown User"
					if reportedUser != nil {
						reportedUsername = reportedUser.Username
					}

					// Send email notification in background
					go h.sendReportAcceptedEmail(ctx, reporter.Email, reportedUsername, report.Reason, req.AdminNotes)
				}
			}
		}
	}

	log.Printf("[UpdateReportStatus] Successfully updated report %s to status %s", req.ReportId, req.Status)
	return &pb.UpdateReportStatusResponse{
		Success: true,
		Message: "Report status updated successfully",
	}, nil
}

// sendPremiumRequestDecisionEmail sends an email to the user about the decision on their premium verification request
func (h *UserHandler) sendPremiumRequestDecisionEmail(ctx context.Context, userEmail, userName string, status domain.PremiumVerificationStatus, reason string) error {
	if h.cfg.Email.SenderEmail == "" || h.cfg.Email.SMTPHost == "" || h.cfg.Email.SMTPPassword == "" {
		log.Printf("WARN: Premium decision email sending skipped for %s: Email service not fully configured.", userEmail)
		return nil
	}

	statusText := "processed"
	statusColor := "#6b7280"
	if status == domain.StatusApproved {
		statusText = "approved"
		statusColor = "#16a34a"
	} else if status == domain.StatusRejected {
		statusText = "rejected"
		statusColor = "#dc2626"
	}

	m := gomail.NewMessage()
	m.SetHeader("From", fmt.Sprintf("%s <%s>", h.cfg.Email.SenderName, h.cfg.Email.SenderEmail))
	m.SetHeader("To", userEmail)
	m.SetHeader("Subject", "Premium Verification Update - "+h.cfg.AppName)

	htmlBody := fmt.Sprintf(`
		<!DOCTYPE html>
		<html>
		<head>
			<meta charset="UTF-8">
			<title>Premium Verification Update</title>
		</head>
		<body style="font-family: Arial, sans-serif; padding: 20px; background-color: #f5f5f5;">
			<div style="max-width: 600px; margin: 0 auto; background-color: white; padding: 30px; border-radius: 10px; box-shadow: 0 2px 10px rgba(0,0,0,0.1);">
				<div style="text-align: center; margin-bottom: 30px;">
					<h1 style="color: #2563eb; margin: 0;">%s</h1>
					<p style="color: #6b7280; margin: 5px 0 0 0;">Premium Verification Update</p>
				</div>
				
				<div style="border-left: 4px solid %s; padding: 15px; margin-bottom: 20px; background-color: #f9fafb;">
					<h2 style="color: %s; margin: 0 0 10px 0; font-size: 18px;">Your Premium Verification Request Has Been %s</h2>
					<p style="color: #374151; margin: 0;">Dear %s,</p>
				</div>

				%s

				<div style="text-align: center; padding-top: 20px; border-top: 1px solid #e5e7eb;">
					<p style="color: #6b7280; margin: 0 0 10px 0;">Thank you for using our platform!</p>
					<p style="color: #6b7280; margin: 0; font-size: 14px;">- The %s Team</p>
				</div>
			</div>
		</body>
		</html>
	`, h.cfg.AppName, statusColor, statusColor, statusText, userName,
		func() string {
			if reason != "" {
				return fmt.Sprintf(`
				<div style="background-color: #eff6ff; padding: 15px; border-radius: 8px; margin-bottom: 25px;">
					<h3 style="color: #1d4ed8; margin: 0 0 10px 0;">Admin Notes:</h3>
					<p style="color: #1e40af; margin: 0;">%s</p>
				</div>`, reason)
			}
			return ""
		}(), h.cfg.AppName)

	m.SetBody("text/html", htmlBody)

	d := gomail.NewDialer(
		h.cfg.Email.SMTPHost, h.cfg.Email.SMTPPort,
		h.cfg.Email.SMTPUsername, h.cfg.Email.SMTPPassword,
	)
	log.Printf("Attempting to send premium decision email to %s", userEmail)
	errCh := make(chan error, 1)

	go func() {
		errCh <- d.DialAndSend(m)
	}()

	select {
	case <-ctx.Done():
		log.Printf("Sending premium decision email to %s canceled: %v", userEmail, ctx.Err())
		return ctx.Err()
	case err := <-errCh:
		if err != nil {
			log.Printf("ERROR sending premium decision email to %s: %v", userEmail, err)
			return err
		}
		log.Printf("Premium decision email successfully sent to %s", userEmail)
		return nil
	}
}

// AdminGetNewsletterSubscribers returns all users who are subscribed to newsletters
func (h *UserHandler) AdminGetNewsletterSubscribers(ctx context.Context, req *pb.AdminGetNewsletterSubscribersRequest) (*pb.AdminGetNewsletterSubscribersResponse, error) {
	log.Printf("user_handler.go: AdminGetNewsletterSubscribers called by admin: %s", req.AdminId)

	// Get all subscribed users
	users, err := h.userRepo.GetSubscribedUsers()
	if err != nil {
		log.Printf("ERROR [AdminGetNewsletterSubscribers]: Failed to get subscribed users: %v", err)
		return nil, status.Errorf(codes.Internal, "Failed to get newsletter subscribers")
	}

	// Convert to response format
	var userInfos []*pb.UserInfo
	for _, user := range users {
		userInfo := &pb.UserInfo{
			Id:             user.ID.String(),
			Username:       user.Username,
			Name:           user.Name,
			Email:          user.Email,
			ProfilePicture: user.ProfilePicture,
			IsVerified:     user.IsVerified,
			CreatedAt:      timestamppb.New(user.CreatedAt),
		}
		userInfos = append(userInfos, userInfo)
	}

	log.Printf("AdminGetNewsletterSubscribers successfully retrieved %d newsletter subscribers", len(userInfos))

	return &pb.AdminGetNewsletterSubscribersResponse{
		Users:      userInfos,
		TotalCount: int64(len(userInfos)),
	}, nil
}

// ReportUser allows a user to report another user
func (h *UserHandler) ReportUser(ctx context.Context, req *pb.ReportUserRequest) (*pb.ReportUserResponse, error) {
	log.Printf("user_handler.go: ReportUser called by user: %s to report user: %s", req.ReporterUserId, req.ReportedUsername)

	// Parse reporter ID
	reporterID, err := uuid.Parse(req.ReporterUserId)
	if err != nil {
		log.Printf("ERROR [ReportUser]: Invalid reporter user ID: %s", req.ReporterUserId)
		return nil, status.Errorf(codes.InvalidArgument, "Invalid reporter user ID")
	}

	// Validate inputs
	if req.ReportedUsername == "" {
		return nil, status.Errorf(codes.InvalidArgument, "Reported username is required")
	}

	if req.Reason == "" {
		return nil, status.Errorf(codes.InvalidArgument, "Report reason is required")
	}

	// Find the reported user by username
	reportedUser, err := h.userRepo.FindByUsername(req.ReportedUsername)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			log.Printf("ERROR [ReportUser]: User not found: %s", req.ReportedUsername)
			return nil, status.Errorf(codes.NotFound, "User not found")
		}
		log.Printf("ERROR [ReportUser]: Failed to find user %s: %v", req.ReportedUsername, err)
		return nil, status.Errorf(codes.Internal, "Failed to find user")
	}

	// Check if user is trying to report themselves
	if reporterID == reportedUser.ID {
		return nil, status.Errorf(codes.InvalidArgument, "Cannot report yourself")
	}

	// Create the report
	report := &domain.UserReport{
		ReporterID: reporterID,
		ReportedID: reportedUser.ID,
		Reason:     req.Reason,
		Status:     domain.ReportStatusPending,
	}

	err = h.reportRepo.CreateReport(report)
	if err != nil {
		log.Printf("ERROR [ReportUser]: Failed to create report: %v", err)
		return nil, status.Errorf(codes.Internal, "Failed to create report")
	}

	log.Printf("ReportUser successfully created report ID: %s", report.ID)

	return &pb.ReportUserResponse{
		Success: true,
		Message: "User reported successfully",
	}, nil
}

// CompleteGoogleUserProfile updates a Google user's profile with additional information
func (h *UserHandler) CompleteGoogleUserProfile(ctx context.Context, req *pb.CompleteGoogleUserProfileRequest) (*pb.CompleteGoogleUserProfileResponse, error) {
	log.Printf("CompleteGoogleUserProfile called")

	// Extract user ID from metadata
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		log.Printf("ERROR [CompleteGoogleUserProfile]: No metadata found")
		return nil, status.Error(codes.Unauthenticated, "No metadata found")
	}

	userIDSlice := md.Get("user_id")
	if len(userIDSlice) == 0 {
		log.Printf("ERROR [CompleteGoogleUserProfile]: No user_id in metadata")
		return nil, status.Error(codes.Unauthenticated, "No user_id in metadata")
	}

	userID, err := uuid.Parse(userIDSlice[0])
	if err != nil {
		log.Printf("ERROR [CompleteGoogleUserProfile]: Invalid user_id format: %v", err)
		return nil, status.Error(codes.InvalidArgument, "Invalid user_id format")
	}

	// Get user from database
	user, err := h.userRepo.FindByID(userID)
	if err != nil {
		log.Printf("ERROR [CompleteGoogleUserProfile]: Failed to find user: %v", err)
		return nil, status.Error(codes.NotFound, "User not found")
	}

	// Check if user status is valid
	if err := h.checkUserStatus(user); err != nil {
		return nil, err
	}

	// Validate date of birth if provided
	if req.DateOfBirth != "" {
		parsedDate, err := time.Parse("2006-01-02", req.DateOfBirth)
		if err != nil {
			log.Printf("ERROR [CompleteGoogleUserProfile]: Invalid date format: %v", err)
			return nil, status.Error(codes.InvalidArgument, "Invalid date format. Use YYYY-MM-DD")
		}

		// Validate age (must be at least 13 years old)
		if !validation.ValidateAge(parsedDate) {
			log.Printf("ERROR [CompleteGoogleUserProfile]: User must be at least 13 years old")
			return nil, status.Error(codes.InvalidArgument, "You must be at least 13 years old to register")
		}

		user.DateOfBirth = &parsedDate
	}

	// Validate gender if provided
	if req.Gender != "" {
		validGenders := map[string]bool{
			"male":   true,
			"female": true,
			"other":  true,
		}

		gender := strings.ToLower(req.Gender)
		if !validGenders[gender] {
			log.Printf("ERROR [CompleteGoogleUserProfile]: Invalid gender: %s", req.Gender)
			return nil, status.Error(codes.InvalidArgument, "Invalid gender. Use 'male', 'female', or 'other'")
		}
		user.Gender = gender
	}

	// Update user
	err = h.userRepo.Update(user)
	if err != nil {
		log.Printf("ERROR [CompleteGoogleUserProfile]: Failed to update user: %v", err)
		return nil, status.Error(codes.Internal, "Failed to update user profile")
	}

	log.Printf("CompleteGoogleUserProfile successfully updated user: %s", user.ID)

	return &pb.CompleteGoogleUserProfileResponse{
		Success: true,
		Message: "Google user profile completed successfully",
	}, nil
}

// FollowUser allows a user to follow another user
func (h *UserHandler) FollowUser(ctx context.Context, req *pb.FollowUserRequest) (*pb.FollowUserResponse, error) {
	log.Printf("FollowUser called: follower_id=%s, followed_username=%s", req.FollowerUserId, req.FollowedUsername)

	// Parse follower user ID
	followerID, err := uuid.Parse(req.FollowerUserId)
	if err != nil {
		log.Printf("ERROR [FollowUser]: Invalid follower_user_id format: %v", err)
		return nil, status.Error(codes.InvalidArgument, "Invalid follower_user_id format")
	}

	// Validate request
	if req.FollowedUsername == "" {
		log.Printf("ERROR [FollowUser]: followed_username is required")
		return nil, status.Error(codes.InvalidArgument, "followed_username is required")
	}

	// Get follower user
	followerUser, err := h.userRepo.FindByID(followerID)
	if err != nil {
		log.Printf("ERROR [FollowUser]: Failed to find follower user: %v", err)
		return nil, status.Error(codes.NotFound, "Follower user not found")
	}

	// Check follower user status
	if err := h.checkUserStatus(followerUser); err != nil {
		return nil, err
	}

	// Get followed user by username
	followedUser, err := h.userRepo.FindByUsername(req.FollowedUsername)
	if err != nil {
		log.Printf("ERROR [FollowUser]: Failed to find followed user: %v", err)
		return nil, status.Error(codes.NotFound, "User to follow not found")
	}

	// Check if user is trying to follow themselves
	if followerID == followedUser.ID {
		log.Printf("ERROR [FollowUser]: User trying to follow themselves")
		return nil, status.Error(codes.InvalidArgument, "Cannot follow yourself")
	}

	// Check if already following
	isFollowing, err := h.followRepo.IsFollowing(followerID, followedUser.ID)
	if err != nil {
		log.Printf("ERROR [FollowUser]: Failed to check follow status: %v", err)
		return nil, status.Error(codes.Internal, "Failed to check follow status")
	}

	if isFollowing {
		log.Printf("ERROR [FollowUser]: User already following")
		return nil, status.Error(codes.AlreadyExists, "Already following this user")
	}

	// Check if the followed user has blocked the follower
	isBlocked, err := h.blockRepo.IsBlocked(followedUser.ID, followerID)
	if err != nil {
		log.Printf("ERROR [FollowUser]: Failed to check block status: %v", err)
		return nil, status.Error(codes.Internal, "Failed to check block status")
	}

	if isBlocked {
		log.Printf("ERROR [FollowUser]: User is blocked by the target user")
		return nil, status.Error(codes.PermissionDenied, "Cannot follow this user")
	}

	// Create follow relationship
	err = h.followRepo.Follow(followerID, followedUser.ID)
	if err != nil {
		log.Printf("ERROR [FollowUser]: Failed to create follow: %v", err)
		return nil, status.Error(codes.Internal, "Failed to follow user")
	}

	// Update follower count for followed user
	followedUser.FollowerCount++
	err = h.userRepo.Update(followedUser)
	if err != nil {
		log.Printf("WARNING [FollowUser]: Failed to update followed user follower count: %v", err)
	}

	// Update following count for follower user
	followerUser.FollowingCount++
	err = h.userRepo.Update(followerUser)
	if err != nil {
		log.Printf("WARNING [FollowUser]: Failed to update follower user following count: %v", err)
	}

	log.Printf("FollowUser successfully: follower=%s, followed=%s", followerID, followedUser.ID)

	return &pb.FollowUserResponse{
		Success: true,
		Message: fmt.Sprintf("Successfully followed @%s", req.FollowedUsername),
	}, nil
}

// UnfollowUser allows a user to unfollow another user
func (h *UserHandler) UnfollowUser(ctx context.Context, req *pb.UnfollowUserRequest) (*pb.UnfollowUserResponse, error) {
	log.Printf("UnfollowUser called: follower_id=%s, followed_username=%s", req.FollowerUserId, req.FollowedUsername)

	// Parse follower user ID
	followerID, err := uuid.Parse(req.FollowerUserId)
	if err != nil {
		log.Printf("ERROR [UnfollowUser]: Invalid follower_user_id format: %v", err)
		return nil, status.Error(codes.InvalidArgument, "Invalid follower_user_id format")
	}

	// Validate request
	if req.FollowedUsername == "" {
		log.Printf("ERROR [UnfollowUser]: followed_username is required")
		return nil, status.Error(codes.InvalidArgument, "followed_username is required")
	}

	// Get follower user
	followerUser, err := h.userRepo.FindByID(followerID)
	if err != nil {
		log.Printf("ERROR [UnfollowUser]: Failed to find follower user: %v", err)
		return nil, status.Error(codes.NotFound, "Follower user not found")
	}

	// Check follower user status
	if err := h.checkUserStatus(followerUser); err != nil {
		return nil, err
	}

	// Get followed user by username
	followedUser, err := h.userRepo.FindByUsername(req.FollowedUsername)
	if err != nil {
		log.Printf("ERROR [UnfollowUser]: Failed to find followed user: %v", err)
		return nil, status.Error(codes.NotFound, "User to unfollow not found")
	}

	// Check if user is trying to unfollow themselves
	if followerID == followedUser.ID {
		log.Printf("ERROR [UnfollowUser]: User trying to unfollow themselves")
		return nil, status.Error(codes.InvalidArgument, "Cannot unfollow yourself")
	}

	// Check if actually following
	isFollowing, err := h.followRepo.IsFollowing(followerID, followedUser.ID)
	if err != nil {
		log.Printf("ERROR [UnfollowUser]: Failed to check follow status: %v", err)
		return nil, status.Error(codes.Internal, "Failed to check follow status")
	}

	if !isFollowing {
		log.Printf("ERROR [UnfollowUser]: User not following")
		return nil, status.Error(codes.NotFound, "Not following this user")
	}

	// Remove follow relationship
	err = h.followRepo.Unfollow(followerID, followedUser.ID)
	if err != nil {
		log.Printf("ERROR [UnfollowUser]: Failed to unfollow: %v", err)
		return nil, status.Error(codes.Internal, "Failed to unfollow user")
	}

	// Update follower count for followed user
	if followedUser.FollowerCount > 0 {
		followedUser.FollowerCount--
	}
	err = h.userRepo.Update(followedUser)
	if err != nil {
		log.Printf("WARNING [UnfollowUser]: Failed to update followed user follower count: %v", err)
	}

	// Update following count for follower user
	if followerUser.FollowingCount > 0 {
		followerUser.FollowingCount--
	}
	err = h.userRepo.Update(followerUser)
	if err != nil {
		log.Printf("WARNING [UnfollowUser]: Failed to update follower user following count: %v", err)
	}

	log.Printf("UnfollowUser successfully: follower=%s, unfollowed=%s", followerID, followedUser.ID)

	return &pb.UnfollowUserResponse{
		Success: true,
		Message: fmt.Sprintf("Successfully unfollowed @%s", req.FollowedUsername),
	}, nil
}

func (h *UserHandler) SearchUsers(ctx context.Context, req *pb.SearchUsersRequest) (*pb.SearchUsersResponse, error) {
	log.Printf("SearchUsers called with query: '%s', page: %d, limit: %d", req.Query, req.Page, req.Limit)

	// Validate pagination parameters
	page := int(req.Page)
	if page < 1 {
		page = 1
	}

	limit := int(req.Limit)
	if limit < 1 || limit > 100 {
		limit = 10
	}

	// Search users using repository
	users, total, err := h.userRepo.List(page, limit, req.Query)
	if err != nil {
		log.Printf("ERROR [SearchUsers]: Failed to search users: %v", err)
		return nil, status.Errorf(codes.Internal, "Failed to search users")
	}

	log.Printf("SearchUsers found %d users out of %d total", len(users), total)

	// Convert to UserInfo protobuf messages
	userInfos := make([]*pb.UserInfo, 0, len(users))
	for _, user := range users {
		userInfo := &pb.UserInfo{
			Id:              user.ID.String(),
			Username:        user.Username,
			Name:            user.Name,
			Email:           user.Email,
			Bio:             user.Bio,
			ProfilePicture:  user.ProfilePicture,
			Banner:          user.Banner,
			FollowerCount:   user.FollowerCount,
			FollowingCount:  user.FollowingCount,
			IsEmailVerified: user.IsEmailVerified,
			IsVerified:      user.IsVerified,
			IsPrivate:       user.IsPrivate,
			IsBanned:        user.IsBanned,
			IsAdmin:         user.IsAdmin,
		}

		// Set date of birth if available
		if user.DateOfBirth != nil {
			userInfo.DateOfBirth = user.DateOfBirth.Format("2006-01-02")
		}

		// Set gender if available
		if user.Gender != "" {
			userInfo.Gender = user.Gender
		}

		// Set created at timestamp
		if !user.CreatedAt.IsZero() {
			userInfo.CreatedAt = timestamppb.New(user.CreatedAt)
		}

		userInfos = append(userInfos, userInfo)
	}

	// Calculate if there are more results
	hasMore := int64(page*limit) < total

	log.Printf("SearchUsers returning %d users, hasMore: %t", len(userInfos), hasMore)

	return &pb.SearchUsersResponse{
		Users:   userInfos,
		Total:   total,
		HasMore: hasMore,
	}, nil
}

// BlockUser blocks a user by username
func (h *UserHandler) BlockUser(ctx context.Context, req *pb.BlockUserRequest) (*pb.BlockUserResponse, error) {
	log.Printf("BlockUser called: blocker=%s, blocked_username=%s", req.BlockerUserId, req.BlockedUsername)

	// Parse blocker user ID
	blockerID, err := uuid.Parse(req.BlockerUserId)
	if err != nil {
		log.Printf("ERROR [BlockUser]: Invalid blocker user ID: %v", err)
		return &pb.BlockUserResponse{
			Success: false,
			Message: "Invalid blocker user ID",
		}, status.Error(codes.InvalidArgument, "Invalid blocker user ID")
	}

	// Find the user to be blocked by username
	blockedUser, err := h.userRepo.FindByUsername(req.BlockedUsername)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			log.Printf("WARNING [BlockUser]: User not found: %s", req.BlockedUsername)
			return &pb.BlockUserResponse{
				Success: false,
				Message: "User not found",
			}, status.Error(codes.NotFound, "User not found")
		}
		log.Printf("ERROR [BlockUser]: Failed to find user %s: %v", req.BlockedUsername, err)
		return &pb.BlockUserResponse{
			Success: false,
			Message: "Failed to find user",
		}, status.Error(codes.Internal, "Failed to find user")
	}

	// Prevent self-blocking
	if blockerID == blockedUser.ID {
		log.Printf("WARNING [BlockUser]: User %s attempted to block themselves", blockerID.String())
		return &pb.BlockUserResponse{
			Success: false,
			Message: "Cannot block yourself",
		}, status.Error(codes.InvalidArgument, "Cannot block yourself")
	}

	// Block the user
	err = h.blockRepo.BlockUser(blockerID, blockedUser.ID)
	if err != nil {
		log.Printf("ERROR [BlockUser]: Failed to block user %s (ID: %s) by %s: %v", req.BlockedUsername, blockedUser.ID.String(), blockerID.String(), err)
		return &pb.BlockUserResponse{
			Success: false,
			Message: "Failed to block user",
		}, status.Error(codes.Internal, "Failed to block user")
	}

	log.Printf("BlockUser successful: blocker=%s, blocked=%s (ID: %s)", blockerID.String(), req.BlockedUsername, blockedUser.ID.String())

	return &pb.BlockUserResponse{
		Success: true,
		Message: "User blocked successfully",
	}, nil
}

// UnblockUser unblocks a user by username
func (h *UserHandler) UnblockUser(ctx context.Context, req *pb.UnblockUserRequest) (*pb.UnblockUserResponse, error) {
	log.Printf("UnblockUser called: blocker=%s, blocked_username=%s", req.BlockerUserId, req.BlockedUsername)

	// Parse blocker user ID
	blockerID, err := uuid.Parse(req.BlockerUserId)
	if err != nil {
		log.Printf("ERROR [UnblockUser]: Invalid blocker user ID: %v", err)
		return &pb.UnblockUserResponse{
			Success: false,
			Message: "Invalid blocker user ID",
		}, status.Error(codes.InvalidArgument, "Invalid blocker user ID")
	}

	// Find the user to be unblocked by username
	blockedUser, err := h.userRepo.FindByUsername(req.BlockedUsername)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			log.Printf("WARNING [UnblockUser]: User not found: %s", req.BlockedUsername)
			return &pb.UnblockUserResponse{
				Success: false,
				Message: "User not found",
			}, status.Error(codes.NotFound, "User not found")
		}
		log.Printf("ERROR [UnblockUser]: Failed to find user %s: %v", req.BlockedUsername, err)
		return &pb.UnblockUserResponse{
			Success: false,
			Message: "Failed to find user",
		}, status.Error(codes.Internal, "Failed to find user")
	}

	// Unblock the user
	err = h.blockRepo.UnblockUser(blockerID, blockedUser.ID)
	if err != nil {
		log.Printf("ERROR [UnblockUser]: Failed to unblock user %s (ID: %s) by %s: %v", req.BlockedUsername, blockedUser.ID.String(), blockerID.String(), err)
		return &pb.UnblockUserResponse{
			Success: false,
			Message: "Failed to unblock user",
		}, status.Error(codes.Internal, "Failed to unblock user")
	}

	log.Printf("UnblockUser successful: blocker=%s, unblocked=%s (ID: %s)", blockerID.String(), req.BlockedUsername, blockedUser.ID.String())

	return &pb.UnblockUserResponse{
		Success: true,
		Message: "User unblocked successfully",
	}, nil
}

// GetBlockedUsers retrieves the list of users blocked by the given user
func (h *UserHandler) GetBlockedUsers(ctx context.Context, req *pb.GetBlockedUsersRequest) (*pb.GetBlockedUsersResponse, error) {
	log.Printf("GetBlockedUsers called: user_id=%s, page=%d, limit=%d", req.UserId, req.Page, req.Limit)

	// Parse user ID
	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		log.Printf("ERROR [GetBlockedUsers]: Invalid user ID: %v", err)
		return nil, status.Error(codes.InvalidArgument, "Invalid user ID")
	}

	// Validate pagination parameters
	page := int(req.Page)
	limit := int(req.Limit)
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 25
	}

	// Get blocked users from repository
	blockedUsers, total, err := h.blockRepo.GetBlockedUsers(userID, page, limit)
	if err != nil {
		log.Printf("ERROR [GetBlockedUsers]: Failed to get blocked users for user %s: %v", userID.String(), err)
		return nil, status.Error(codes.Internal, "Failed to get blocked users")
	}

	// Convert to protobuf response
	var userInfos []*pb.UserInfo
	for _, user := range blockedUsers {
		if user != nil {
			userInfo := &pb.UserInfo{
				Id:             user.ID.String(),
				Name:           user.Name,
				Username:       user.Username,
				ProfilePicture: user.ProfilePicture,
				IsVerified:     user.IsVerified,
				FollowerCount:  user.FollowerCount,
			}
			userInfos = append(userInfos, userInfo)
		}
	}

	// Calculate if there are more pages
	hasMore := int64(page*limit) < total

	log.Printf("GetBlockedUsers successful: user_id=%s, returned %d users, page=%d, has_more=%t", userID.String(), len(userInfos), page, hasMore)

	return &pb.GetBlockedUsersResponse{
		Users:   userInfos,
		HasMore: hasMore,
		Total:   total,
	}, nil
}
