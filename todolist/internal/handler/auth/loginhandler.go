// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package auth

import (
	"net/http"

	"todolist/internal/httputil"
	"todolist/internal/logic/auth"
	"todolist/internal/session"
	"todolist/internal/svc"
	"todolist/internal/types"
)

func LoginHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		req, ok := httputil.Parse[types.LoginReq](w, r)
		if !ok {
			return
		}
		resp, token, err := auth.NewLoginLogic(r.Context(), svcCtx).Login(req)
		if err == nil {
			session.SetCookie(w, token, svcCtx.Config.SecureCookie)
		}
		httputil.Respond(w, r, resp, err)
	}
}
