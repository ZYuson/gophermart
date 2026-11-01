package session

import (
	"context"
	"net/http"
	"time"

	"todolist/internal/apperr"
)

const (
	CookieName = "todolist_sid"
	SessionTTL = 7 * 24 * time.Hour
)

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

func ClearCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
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