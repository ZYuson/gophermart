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

type DeleteTodoLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeleteTodoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteTodoLogic {
	return &DeleteTodoLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeleteTodoLogic) DeleteTodo(req *types.TodoIDReq) (*types.OkResp, error) {
	userID, err := session.RequireUserID(l.ctx)
	if err != nil {
		return nil, err
	}

	tx := l.svcCtx.DB.WithContext(l.ctx).
		Where("id = ? AND user_id = ?", req.ID, userID).
		Delete(&model.Todo{})
	if tx.Error != nil {
		return nil, tx.Error
	}
	if tx.RowsAffected == 0 {
		return nil, apperr.NotFound("待办不存在")
	}

	return &types.OkResp{Message: "已删除"}, nil
}
