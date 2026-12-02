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

func CreateTodoHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		req, ok := httputil.Parse[types.CreateTodoReq](w, r)
		if !ok {
			return
		}
		resp, err := todo.NewCreateTodoLogic(r.Context(), svcCtx).CreateTodo(req)
		httputil.Respond(w, r, resp, err)
	}
}
