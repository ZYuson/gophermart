// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package auth

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"

	"todolist/internal/logic/auth"
	"todolist/internal/session"
	"todolist/internal/svc"
)

func LogoutHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var token string
		if c, err := r.Cookie(session.CookieName); err == nil {
			token = c.Value
		}
		resp, err := auth.NewLogoutLogic(r.Context(), svcCtx).Logout(token)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		session.ClearCookie(w)
		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}
