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
	"todolist/internal/validate"
)

type UpdateTodoLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateTodoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateTodoLogic {
	return &UpdateTodoLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateTodoLogic) UpdateTodo(req *types.UpdateTodoReq) (*types.TodoItem, error) {
	userID, err := session.RequireUserID(l.ctx)
	if err != nil {
		return nil, err
	}
	title, err := validate.Title(req.Title)
	if err != nil {
		return nil, err
	}
	if err := validate.Content(req.Content); err != nil {
		return nil, err
	}
	dueAt, err := parseDueAt(req.DueAt)
	if err != nil {
		return nil, err
	}

	todo, err := l.svcCtx.Todos.Update(l.ctx, userID, req.ID, store.TodoPatch{
		Title:     title,
		Content:   req.Content,
		Completed: req.Completed,
		DueAt:     dueAt,
	})
	if err != nil {
		return nil, err
	}
	item := toItem(*todo)
	return &item, nil
}
