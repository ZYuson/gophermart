// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package auth

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	
	"todolist/internal/session"
	"todolist/internal/types"
	"todolist/internal/svc"
)

func LogoutHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if c, err := r.Cookie(session.CookieName); err == nil {
			if err := svcCtx.Sessions.Delete(r.Context(), session.HashToken(c.Value)); err != nil {
				httpx.ErrorCtx(r.Context(), w, err)
				return
			}
		}
		session.ClearCookie(w)
		httpx.OkJsonCtx(r.Context(), w, types.OkResp{Message: "已退出"})
	}
}
