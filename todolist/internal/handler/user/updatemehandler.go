// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package user

import (
	"net/http"

	"todolist/internal/httputil"
	"todolist/internal/logic/user"
	"todolist/internal/svc"
	"todolist/internal/types"
)

func UpdateMeHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		req, ok := httputil.Parse[types.UpdateMeReq](w, r)
		if !ok {
			return
		}
		resp, err := user.NewUpdateMeLogic(r.Context(), svcCtx).UpdateMe(req)
		httputil.Respond(w, r, resp, err)
	}
}
