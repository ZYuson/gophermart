// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package todo

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"

	"todolist/internal/session"
	"todolist/internal/store"
	"todolist/internal/svc"
	"todolist/internal/types"
)

type ListTodosLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListTodosLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListTodosLogic {
	return &ListTodosLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListTodosLogic) ListTodos(req *types.ListTodosReq) (*types.TodoListResp, error) {
	userID, err := session.RequireUserID(l.ctx)
	if err != nil {
		return nil, err
	}
	f := store.TodoFilter{
		UserID: userID, Status: req.Status, Keyword: req.Keyword,
		Sort: req.Sort, Page: req.Page, PageSize: req.PageSize,
	}
	if err := f.Normalize(); err != nil {
		return nil, err
	}
	todos, total, err := l.svcCtx.Todos.List(l.ctx, f)
	if err != nil {
		return nil, err
	}
	items := make([]types.TodoItem, 0, len(todos))
	for _, t := range todos {
		items = append(items, toItem(t))
	}
	return &types.TodoListResp{
		Items:    items,
		Total:    total,
		Page:     f.Page,
		PageSize: f.PageSize,
	}, nil
}
