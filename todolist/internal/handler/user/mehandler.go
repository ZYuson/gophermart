// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package user

import (
	"net/http"

	"todolist/internal/httputil"
	"todolist/internal/logic/user"
	"todolist/internal/svc"
)

func MeHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		resp, err := user.NewMeLogic(r.Context(), svcCtx).Me()
		httputil.Respond(w, r, resp, err)
	}
}
