package utils

import (
	"context"
	"log"
	"time"

	"net/http"
)

type contextKey string

const (
	UserIDKey   contextKey = "userID"
	UsernameKey contextKey = "username"
)

func AddToContext(ctx context.Context, key contextKey, value interface{}) context.Context {
	return context.WithValue(ctx, key, value)
}

// userIDValue, found := utils.GetFromContext(r, utils.UserIDKey)
// if !found {
//
//	    log.Println("UserID tidak ditemukan dalam konteks")
//	    return
//	}
//
// userIDStr, ok := userIDValue.(string)
// if !ok {
//
//	    log.Println("UserID dalam konteks bukan string")
//	    return
//	}
func GetFromContext(r *http.Request, key contextKey) (interface{}, bool) {
	value := r.Context().Value(key)

	return value, value != nil
}

func GetFromContextString(r *http.Request, key contextKey) (string, bool) {
	value, found := GetFromContext(r, key)
	if !found {
		return "", false
	}

	strValue, ok := value.(string)
	if !ok {

		log.Printf("Peringatan: Nilai untuk kunci konteks '%s' ditemukan tapi bukan string (tipe: %T)", key, value)
	}
	return strValue, ok
}

/*
func GetFromContextInt(r *http.Request, key ContextKey) (int, bool) {
	value, found := GetFromContext(r, key)
	if !found {
		return 0, false
	}
	intValue, ok := value.(int)
	return intValue, ok
}
*/

func GetUserIDFromContext(ctx context.Context) string {
	userID, _ := ctx.Value(UserIDKey).(string)
	return userID
}

func SetUserIDInContext(ctx context.Context, userID string) context.Context {
	return context.WithValue(ctx, UserIDKey, userID)
}

const DefaultTimeout = 20 * time.Second

func WithTimeout(duration time.Duration) (context.Context, context.CancelFunc) {
	if duration <= 0 {
		duration = DefaultTimeout
	}
	return context.WithTimeout(context.Background(), duration)
}

func WithTimeoutFromContext(parentCtx context.Context, duration time.Duration) (context.Context, context.CancelFunc) {
	timeout := duration
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	return context.WithTimeout(parentCtx, timeout)
}

func GetUsernameFromContext(ctx context.Context) string {
	username, _ := ctx.Value(UsernameKey).(string)
	return username
}
