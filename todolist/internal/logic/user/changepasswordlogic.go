// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package user

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"

	"todolist/internal/apperr"
	"todolist/internal/model"
	"todolist/internal/session"
	"todolist/internal/svc"
	"todolist/internal/types"
	"todolist/internal/validate"
)

type ChangePasswordLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewChangePasswordLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ChangePasswordLogic {
	return &ChangePasswordLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ChangePasswordLogic) ChangePassword(req *types.ChangePasswordReq) (*types.OkResp, error) {
	userID, err := session.RequireUserID(l.ctx)
	if err != nil {
		return nil, err
	}
	if err := validate.Password(req.NewPassword); err != nil {
		return nil, err
	}

	user, err := l.svcCtx.Users.GetByID(l.ctx, userID)
	if err != nil {
		return nil, err
	}
	if !user.CheckPassword(req.OldPassword) {
		return nil, apperr.BadRequest("原密码不正确")
	}

	hash, err := model.HashPassword(req.NewPassword)
	if err != nil {
		return nil, err
	}

	// 改密码和踢掉所有设备必须一起成功
	if err := l.svcCtx.Users.UpdatePassword(l.ctx, userID, hash); err != nil {
		return nil, err
	}

	return &types.OkResp{Message: "密码已修改，请重新登录"}, nil
}
