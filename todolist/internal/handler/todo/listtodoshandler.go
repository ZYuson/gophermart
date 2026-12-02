// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package todo

import (
	"net/http"

	"todolist/internal/httputil"
	"todolist/internal/logic/todo"
	"todolist/internal/svc"
	"todolist/internal/types"
)

func ListTodosHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		req, ok := httputil.Parse[types.ListTodosReq](w, r)
		if !ok {
			return
		}
		resp, err := todo.NewListTodosLogic(r.Context(), svcCtx).ListTodos(req)
		httputil.Respond(w, r, resp, err)
	}
}
