package utils

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"time"

	"github.com/Acad600-TPA/WEB-VM-242/api-gateway/config"
)

const OauthStateCookieName = "oauthstate_csrf"

func GenerateOauthState() (string, error) {
	b := make([]byte, 32)
	_, err := rand.Read(b)
	if err != nil {
		log.Printf("ERROR: GenerateOauthState - Failed to read random bytes: %v", err)
		return "", fmt.Errorf("gagal generate random state: %w", err)
	}

	state := base64.RawURLEncoding.EncodeToString(b)
	return state, nil
}

func SetOauthStateCookie(w http.ResponseWriter, r *http.Request, state string) {
	expiration := time.Now().Add(15 * time.Minute)
	secureFlag := r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https"

	http.SetCookie(w, &http.Cookie{
		Name:     OauthStateCookieName,
		Value:    state,
		Expires:  expiration,
		MaxAge:   int(15 * 60),
		HttpOnly: true,
		Secure:   secureFlag,
		Path:     "/",
		SameSite: http.SameSiteLaxMode,
	})

}

func ClearOauthStateCookie(w http.ResponseWriter, r *http.Request) {
	secureFlag := r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https"

	http.SetCookie(w, &http.Cookie{
		Name:     OauthStateCookieName,
		Value:    "",
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   secureFlag,
		Path:     "/",
		SameSite: http.SameSiteLaxMode,
	})

}

func RedirectToFrontendWithError(w http.ResponseWriter, r *http.Request, errorMsg string) {

	if config.FrontendOAuthCallbackURL == "" {
		log.Printf("ERROR: Cannot redirect to frontend with error '%s', FRONTEND_OAUTH_CALLBACK_URL is not configured.", errorMsg)

		SendErrorResponse(w, http.StatusInternalServerError, "Terjadi kesalahan konfigurasi callback.")
		return
	}

	encodedError := url.QueryEscape(errorMsg)

	redirectURL := fmt.Sprintf("%s#error=%s", config.FrontendOAuthCallbackURL, encodedError)

	log.Printf("Redirecting to frontend (%s) with error fragment: %s", config.FrontendOAuthCallbackURL, errorMsg)

	http.Redirect(w, r, redirectURL, http.StatusSeeOther)
}
