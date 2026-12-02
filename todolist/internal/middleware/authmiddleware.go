// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package middleware

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/rest/httpx"

	"todolist/internal/apperr"
	"todolist/internal/session"
	"todolist/internal/store"
)

func Auth(sessions *store.SessionStore, secureCookie bool) rest.Middleware {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			c, err := r.Cookie(session.CookieName)
			if err != nil {
				httpx.ErrorCtx(ctx, w, apperr.Unauthorized("请先登录"))
				return
			}
			sess, err := sessions.Get(ctx, session.HashToken(c.Value))
			if err != nil {
				httpx.ErrorCtx(ctx, w, err)
				return
			}
			if sess == nil {
				session.ClearCookie(w, secureCookie)
				httpx.ErrorCtx(ctx, w, apperr.Unauthorized("登录已失效，请重新登录"))
				return
			}
			next(w, r.WithContext(session.WithUserID(ctx, sess.UserID)))
		}
	}
}
