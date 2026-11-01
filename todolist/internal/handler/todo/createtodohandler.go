// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package todo

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"

	"todolist/internal/apperr"
	"todolist/internal/logic/todo"
	"todolist/internal/svc"
	"todolist/internal/types"
)

func CreateTodoHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.CreateTodoReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, apperr.BadRequest("请求参数格式不正确"))
			return
		}

		l := todo.NewCreateTodoLogic(r.Context(), svcCtx)
		resp, err := l.CreateTodo(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
