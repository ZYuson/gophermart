// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package todo

import (
	"context"
	"errors"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"

	"todolist/internal/apperr"
	"todolist/internal/model"
	"todolist/internal/session"
	"todolist/internal/svc"
	"todolist/internal/types"
)

type GetTodoLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetTodoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetTodoLogic {
	return &GetTodoLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetTodoLogic) GetTodo(req *types.TodoIDReq) (*types.TodoItem, error) {
	userID, err := session.RequireUserID(l.ctx)
	if err != nil {
		return nil, err
	}

	var todo model.Todo
	// user_id 直接进 WHERE：别人的待办在这里就是"不存在"
	err = l.svcCtx.DB.WithContext(l.ctx).
		Where("id = ? AND user_id = ?", req.ID, userID).
		Take(&todo).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.NotFound("待办不存在")
	}
	if err != nil {
		return nil, err
	}

	item := toItem(todo)
	return &item, nil
}
