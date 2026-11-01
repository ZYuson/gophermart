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

func (l *ListTodosLogic) ListTodos() (*types.TodoListResp, error) {
	userID, err := session.RequireUserID(l.ctx)
	if err != nil {
		return nil, err
	}

	var todos []model.Todo
	if err := l.svcCtx.DB.WithContext(l.ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC, id DESC").
		Find(&todos).Error; err != nil {
		return nil, err
	}

	items := make([]types.TodoItem, 0, len(todos)) // 空列表序列化成 []，不是 null
	for _, t := range todos {
		items = append(items, toItem(t))
	}
	return &types.TodoListResp{Items: items}, nil
}
