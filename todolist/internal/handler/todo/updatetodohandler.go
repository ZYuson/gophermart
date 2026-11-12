// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package todo

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"github.com/zeromicro/go-zero/core/logx"

	"todolist/internal/apperr"
	"todolist/internal/logic/todo"
	"todolist/internal/svc"
	"todolist/internal/types"
)

func UpdateTodoHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.UpdateTodoReq
		if err := httpx.Parse(r, &req); err != nil {
			logx.WithContext(r.Context()).Errorf("parse update todo: %v", err)
			httpx.ErrorCtx(r.Context(), w, apperr.BadRequest("请求参数格式不正确"))
			return
		}

		l := todo.NewUpdateTodoLogic(r.Context(), svcCtx)
		resp, err := l.UpdateTodo(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
