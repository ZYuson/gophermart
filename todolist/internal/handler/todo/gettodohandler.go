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

func GetTodoHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		req, ok := httputil.Parse[types.TodoIDReq](w, r)
		if !ok {
			return
		}
		resp, err := todo.NewGetTodoLogic(r.Context(), svcCtx).GetTodo(req)
		httputil.Respond(w, r, resp, err)
	}
}
