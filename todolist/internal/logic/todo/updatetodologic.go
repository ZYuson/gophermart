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
	if req.Title == "" {
		return nil, apperr.BadRequest("标题不能为空")
	}
	dueAt, err := parseDueAt(req.DueAt)
	if err != nil {
		return nil, err
	}

	// 用 map：completed=false 和 due_at=nil 才写得进去
	err = l.svcCtx.DB.WithContext(l.ctx).Model(&model.Todo{}).
		Where("id = ? AND user_id = ?", req.ID, userID).
		Updates(map[string]any{
			"title":     req.Title,
			"content":   req.Content,
			"completed": req.Completed,
			"due_at":    dueAt,
		}).Error
	if err != nil {
		return nil, err
	}

	// 再查一次：既能拿最新的 updated_at，也能判断"这条到底存不存在"
	var todo model.Todo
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
