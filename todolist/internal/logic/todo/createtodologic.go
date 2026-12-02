// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package todo

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"

	"todolist/internal/model"
	"todolist/internal/session"
	"todolist/internal/svc"
	"todolist/internal/types"
	"todolist/internal/validate"
)

type CreateTodoLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreateTodoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateTodoLogic {
	return &CreateTodoLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreateTodoLogic) CreateTodo(req *types.CreateTodoReq) (*types.TodoItem, error) {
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
	todo := model.Todo{
		UserID:  userID,
		Title:   title,
		Content: req.Content,
		DueAt:   dueAt,
	}
	if err := l.svcCtx.Todos.Create(l.ctx, &todo); err != nil {
		return nil, err
	}
	item := toItem(todo)
	return &item, nil
}
