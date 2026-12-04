package middleware

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/Acad600-TPA/WEB-VM-242/api-gateway/config"
	"github.com/Acad600-TPA/WEB-VM-242/api-gateway/lib/utils"
	pbUser "github.com/Acad600-TPA/WEB-VM-242/api-gateway/proto/user"
	"github.com/golang-jwt/jwt/v5"
	"github.com/sirupsen/logrus"
	"google.golang.org/grpc/metadata"
)

type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Extract user agent and real IP
		userAgent := r.Header.Get("User-Agent")
		realIP := getRealIP(r)

		config.LogInfo("http_request_started", logrus.Fields{
			"component":    "middleware",
			"operation":    "http_request",
			"method":       r.Method,
			"path":         r.URL.Path,
			"query":        r.URL.RawQuery,
			"remote_addr":  realIP,
			"user_agent":   userAgent,
			"content_type": r.Header.Get("Content-Type"),
		})

		rw := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}
		next.ServeHTTP(rw, r)

		duration := time.Since(start)

		// Determine log level based on status code
		fields := logrus.Fields{
			"component":   "middleware",
			"operation":   "http_request",
			"method":      r.Method,
			"path":        r.URL.Path,
			"status_code": rw.statusCode,
			"status_text": http.StatusText(rw.statusCode),
			"duration_ms": duration.Milliseconds(),
			"duration":    duration.String(),
			"remote_addr": realIP,
		}

		// Log based on status code
		if rw.statusCode >= 500 {
			config.LogErrorMsg("http_request_completed_with_server_error", fields)
		} else if rw.statusCode >= 400 {
			config.LogWarn("http_request_completed_with_client_error", fields)
		} else {
			config.LogInfo("http_request_completed_successfully", fields)
		}
	})
}

// getRealIP extracts the real IP address from request headers
func getRealIP(r *http.Request) string {
	// Check X-Forwarded-For header first
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		// X-Forwarded-For can contain multiple IPs, take the first one
		if idx := strings.Index(xff, ","); idx >= 0 {
			return strings.TrimSpace(xff[:idx])
		}
		return strings.TrimSpace(xff)
	}

	// Check X-Real-IP header
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return strings.TrimSpace(xri)
	}

	// Fall back to RemoteAddr
	return r.RemoteAddr
}

func CorsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		configuredOrigin := config.FrontendOrigin
		requestOrigin := r.Header.Get("Origin")
		allowedOrigins := []string{configuredOrigin}

		if strings.HasSuffix(configuredOrigin, ":80") && strings.HasPrefix(configuredOrigin, "http://") {
			originWithoutPort := strings.TrimSuffix(configuredOrigin, ":80")
			if originWithoutPort != configuredOrigin {
				allowedOrigins = append(allowedOrigins, originWithoutPort)
			}
		} else if strings.HasSuffix(configuredOrigin, ":443") && strings.HasPrefix(configuredOrigin, "https://") {
			originWithoutPort := strings.TrimSuffix(configuredOrigin, ":443")
			if originWithoutPort != configuredOrigin {
				allowedOrigins = append(allowedOrigins, originWithoutPort)
			}
		}

		w.Header().Set("Vary", "Origin")

		isOriginAllowed := false
		if requestOrigin != "" {
			for _, allowed := range allowedOrigins {
				if requestOrigin == allowed {
					isOriginAllowed = true
					break
				}
			}
		} else if configuredOrigin == "*" {
			isOriginAllowed = true
			requestOrigin = "*"
		}

		if isOriginAllowed {
			w.Header().Set("Access-Control-Allow-Origin", requestOrigin)
			w.Header().Set("Access-Control-Allow-Credentials", "true")
		} else if requestOrigin != "" {
			config.LogWarn("cors_origin_not_allowed", logrus.Fields{
				"component":       "middleware",
				"operation":       "cors_check",
				"request_origin":  requestOrigin,
				"allowed_origins": allowedOrigins,
			})
		}

		if r.Method == http.MethodOptions {
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS, PATCH")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With, Accept")
			if isOriginAllowed {
				w.WriteHeader(http.StatusOK)
			} else {

				w.WriteHeader(http.StatusNoContent)
			}
			return
		}

		next.ServeHTTP(w, r)
	})
}

func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		config.LogDebug("auth_middleware_processing_request", logrus.Fields{
			"component": "middleware",
			"operation": "auth_check",
			"method":    r.Method,
			"path":      r.URL.Path,
		})

		authHeader := r.Header.Get("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			config.LogWarn("auth_header_missing_or_invalid_format", logrus.Fields{
				"component":   "middleware",
				"operation":   "auth_check",
				"method":      r.Method,
				"path":        r.URL.Path,
				"auth_header": authHeader != "",
			})
			utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized: Token otentikasi tidak ditemukan atau format salah.")
			return
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == "" {
			config.LogWarn("empty_token_string", logrus.Fields{
				"component": "middleware",
				"operation": "auth_check",
				"method":    r.Method,
				"path":      r.URL.Path,
			})
			utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized: Token otentikasi kosong.")
			return
		}

		config.LogDebug("parsing_jwt_token", logrus.Fields{
			"component":    "middleware",
			"operation":    "auth_check",
			"token_length": len(tokenString),
		})

		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("metode signing tidak valid: %v", token.Header["alg"])
			}

			if len(config.JwtSecret) == 0 {
				config.LogErrorMsg("jwt_secret_not_configured", logrus.Fields{
					"component": "middleware",
					"operation": "auth_check",
				})
				return nil, fmt.Errorf("konfigurasi server bermasalah")
			}

			return []byte(config.JwtSecret), nil
		})

		if err != nil {
			errMsg := "Unauthorized: Token tidak valid."
			logLevel := "warn"

			if errors.Is(err, jwt.ErrTokenExpired) {
				errMsg = "Unauthorized: Token sudah kadaluarsa."
				logLevel = "info"
				config.LogInfo("token_expired", logrus.Fields{
					"component": "middleware",
					"operation": "auth_check",
					"method":    r.Method,
					"path":      r.URL.Path,
				})
			} else {
				config.LogWarn("invalid_token_encountered", logrus.Fields{
					"component": "middleware",
					"operation": "auth_check",
					"method":    r.Method,
					"path":      r.URL.Path,
					"error":     err.Error(),
					"log_level": logLevel,
				})
			}
			utils.SendErrorResponse(w, http.StatusUnauthorized, errMsg)
			return
		}

		if !token.Valid {
			config.LogWarn("token_marked_as_invalid", logrus.Fields{
				"component": "middleware",
				"operation": "auth_check",
				"method":    r.Method,
				"path":      r.URL.Path,
			})
			utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized: Token tidak valid.")
			return
		}

		if claims, ok := token.Claims.(jwt.MapClaims); ok {
			userID, userIDOk := claims["sub"].(string)
			if !userIDOk || userID == "" {
				config.LogWarn("token_missing_or_invalid_user_id_claim", logrus.Fields{
					"component": "middleware",
					"operation": "auth_check",
					"method":    r.Method,
					"path":      r.URL.Path,
				})
				utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized: Format token tidak valid (missing UserID).")
				return
			}

			username, _ := claims["username"].(string)
			ctx := r.Context()

			ctx = utils.AddToContext(ctx, utils.UserIDKey, userID)
			if username != "" {
				ctx = utils.AddToContext(ctx, utils.UsernameKey, username)
			}
			r = r.WithContext(ctx)

			config.LogInfo("auth_access_granted", logrus.Fields{
				"component": "middleware",
				"operation": "auth_check",
				"user_id":   userID,
				"username":  username,
				"method":    r.Method,
				"path":      r.URL.Path,
			})
			next.ServeHTTP(w, r)
		} else {
			config.LogWarn("token_invalid_claims_format", logrus.Fields{
				"component": "middleware",
				"operation": "auth_check",
				"method":    r.Method,
				"path":      r.URL.Path,
			})
			utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized: Format klaim token tidak valid.")
			return
		}
	})
}

func GuestOnlyMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader != "" && strings.HasPrefix(authHeader, "Bearer ") {
			tokenString := strings.TrimPrefix(authHeader, "Bearer ")
			if tokenString != "" {

				token, _ := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
					if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
						return nil, fmt.Errorf("signing method invalid")
					}
					if len(config.JwtSecret) == 0 {
						return nil, fmt.Errorf("jwt secret not configured")
					}
					return []byte(config.JwtSecret), nil
				})

				if token != nil && token.Valid {
					config.LogInfo("guest_only_access_blocked_authenticated_user", logrus.Fields{
						"component": "middleware",
						"operation": "guest_only_check",
						"method":    r.Method,
						"path":      r.URL.Path,
					})
					utils.SendErrorResponse(w, http.StatusForbidden, "Forbidden: Anda sudah login.")
					return
				}
			}
		}

		next.ServeHTTP(w, r)
	})
}

func AdminMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID := utils.GetUserIDFromContext(r.Context())
		if userID == "" {
			config.LogWarn("admin_middleware_user_id_missing_from_context", logrus.Fields{
				"component": "middleware",
				"operation": "admin_check",
				"method":    r.Method,
				"path":      r.URL.Path,
			})
			utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized: Token otentikasi tidak ditemukan.")
			return
		}

		config.LogDebug("admin_middleware_checking_user_privileges", logrus.Fields{
			"component": "middleware",
			"operation": "admin_check",
			"user_id":   userID,
			"method":    r.Method,
			"path":      r.URL.Path,
		})

		// Check if user is admin by calling the user service
		ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
		defer cancel()

		md := metadata.New(map[string]string{"user_id": userID})
		ctxWithMetadata := metadata.NewOutgoingContext(ctx, md)

		grpcReq := &pbUser.GetMeRequest{}
		grpcResp, err := config.UserServiceClient.GetMe(ctxWithMetadata, grpcReq)

		if err != nil {
			config.LogError(err, logrus.Fields{
				"component": "middleware",
				"operation": "admin_check",
				"user_id":   userID,
				"method":    r.Method,
				"path":      r.URL.Path,
			}, "failed_to_get_user_data_for_admin_verification")
			utils.SendErrorResponse(w, http.StatusInternalServerError, "Gagal memverifikasi admin privilege.")
			return
		}

		if grpcResp.GetUser() == nil || !grpcResp.GetUser().GetIsAdmin() {
			config.LogWarn("admin_access_denied_insufficient_privileges", logrus.Fields{
				"component": "middleware",
				"operation": "admin_check",
				"user_id":   userID,
				"method":    r.Method,
				"path":      r.URL.Path,
				"is_admin":  grpcResp.GetUser() != nil && grpcResp.GetUser().GetIsAdmin(),
			})
			utils.SendErrorResponse(w, http.StatusForbidden, "Forbidden: Admin privileges required.")
			return
		}

		config.LogInfo("admin_access_granted", logrus.Fields{
			"component": "middleware",
			"operation": "admin_check",
			"user_id":   userID,
			"method":    r.Method,
			"path":      r.URL.Path,
		})
		next.ServeHTTP(w, r)
	})
}
