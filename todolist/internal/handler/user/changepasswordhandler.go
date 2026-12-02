// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package user

import (
	"net/http"

	"todolist/internal/httputil"
	"todolist/internal/logic/user"
	"todolist/internal/session"
	"todolist/internal/svc"
	"todolist/internal/types"
)

func ChangePasswordHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		req, ok := httputil.Parse[types.ChangePasswordReq](w, r)
		if !ok {
			return
		}
		resp, err := user.NewChangePasswordLogic(r.Context(), svcCtx).ChangePassword(req)
		if err == nil {
			session.ClearCookie(w, svcCtx.Config.SecureCookie)
		}
		httputil.Respond(w, r, resp, err)
	}
}
