// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package todo

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"

	"todolist/internal/apperr"
	"todolist/internal/model"
	"todolist/internal/session"
	"todolist/internal/svc"
	"todolist/internal/types"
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
	if req.Title == "" {
		return nil, apperr.BadRequest("标题不能为空")
	}
	dueAt, err := parseDueAt(req.DueAt)
	if err != nil {
		return nil, err
	}
	todo := model.Todo{
		UserID:  userID,
		Title:   req.Title,
		Content: req.Content,
		DueAt:   dueAt,
	}
	if err := l.svcCtx.DB.WithContext(l.ctx).Create(&todo).Error; err != nil {
		return nil, err
	}
	item := toItem(todo)
	return &item, nil
}
