package utils

import (
	"fmt"

	"github.com/Acad600-TPA/WEB-VM-242/api-gateway/config"
	"github.com/golang-jwt/jwt/v5"
)

// ExtractUserIDFromToken extracts the user ID from a JWT token
func ExtractUserIDFromToken(tokenString string) (string, error) {
	if tokenString == "" {
		return "", fmt.Errorf("token string is empty")
	}

	// Parse the token
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("invalid signing method: %v", token.Header["alg"])
		}

		if len(config.JwtSecret) == 0 {
			return nil, fmt.Errorf("JWT secret not configured")
		}

		return []byte(config.JwtSecret), nil
	})

	if err != nil {
		return "", fmt.Errorf("failed to parse token: %w", err)
	}

	if !token.Valid {
		return "", fmt.Errorf("token is not valid")
	}

	// Extract claims
	if claims, ok := token.Claims.(jwt.MapClaims); ok {
		userID, userIDOk := claims["sub"].(string)
		if !userIDOk || userID == "" {
			// Try alternative claim names
			if userIDFromUserId, ok := claims["user_id"].(string); ok && userIDFromUserId != "" {
				return userIDFromUserId, nil
			}
			return "", fmt.Errorf("missing or invalid 'sub' claim in token")
		}
		return userID, nil
	}

	return "", fmt.Errorf("invalid claims format in token")
}
