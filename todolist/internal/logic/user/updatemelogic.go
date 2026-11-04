// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package user

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"

	"todolist/internal/session"
	"todolist/internal/svc"
	"todolist/internal/types"
	"todolist/internal/validate"
)

type UpdateMeLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateMeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateMeLogic {
	return &UpdateMeLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateMeLogic) UpdateMe(req *types.UpdateMeReq) (*types.UserInfo, error) {
	userID, err := session.RequireUserID(l.ctx)
	if err != nil {
		return nil, err
	}
	nickname, err := validate.Nickname(req.Nickname)
	if err != nil {
		return nil, err
	}
	email, err := validate.Email(req.Email)
	if err != nil {
		return nil, err
	}
	
	if err := l.svcCtx.Users.UpdateProfile(l.ctx, userID, nickname, email); err != nil {
		return nil, err
	}

	return &types.UserInfo{ID: userID, Nickname: nickname, Email: email}, nil
}
