// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package auth

import (
	"net/http"

	"todolist/internal/httputil"
	"todolist/internal/logic/auth"
	"todolist/internal/svc"
	"todolist/internal/types"
)

func RegisterHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		req, ok := httputil.Parse[types.RegisterReq](w, r)
		if !ok {
			return
		}
		resp, err := auth.NewRegisterLogic(r.Context(), svcCtx).Register(req)
		httputil.Respond(w, r, resp, err)
	}
}
