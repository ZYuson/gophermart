package session

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"net/http"
	"time"

	"todolist/internal/apperr"
)

const (
	CookieName = "todolist_sid"
	SessionTTL = 7 * 24 * time.Hour
)

func NewToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func SetCookie(w http.ResponseWriter, token string, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(SessionTTL / time.Second),
	})
}

func ClearCookie(w http.ResponseWriter, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
}

type userIDKeyType struct{}

func WithUserID(ctx context.Context, id uint64) context.Context {
	return context.WithValue(ctx, userIDKeyType{}, id)
}

func UserIDFrom(ctx context.Context) (uint64, bool) {
	id, ok := ctx.Value(userIDKeyType{}).(uint64)
	return id, ok
}

func RequireUserID(ctx context.Context) (uint64, error) {
	id, ok := UserIDFrom(ctx)
	if !ok {
		return 0, apperr.Unauthorized("登录已失效，请重新登录")
	}
	return id, nil
}
