// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package auth

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"

	"todolist/internal/model"
	"todolist/internal/svc"
	"todolist/internal/types"
	"todolist/internal/validate"
)

type RegisterLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRegisterLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RegisterLogic {
	return &RegisterLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *RegisterLogic) Register(req *types.RegisterReq) (*types.RegisterResp, error) {
	email, err := validate.Email(req.Email)
	if err != nil {
		return nil, err
	}
	if err := validate.Password(req.Password); err != nil {
		return nil, err
	}
	nickname, err := validate.Nickname(req.Nickname)
	if err != nil {
		return nil, err
	}
	hash, err := model.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}
	user := model.User{
		Email:        email,
		Nickname:     nickname,
		PasswordHash: hash,
	}
	if err := l.svcCtx.Users.Create(l.ctx, &user); err != nil {
		return nil, err
	}
	return &types.RegisterResp{User: types.ToUserInfo(user)}, nil
}
