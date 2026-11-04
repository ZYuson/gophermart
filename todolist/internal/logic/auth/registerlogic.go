// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package auth

import (
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/core/logx"
	"golang.org/x/crypto/bcrypt"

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
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}
	user := model.User{
		Email:        email,
		Nickname:     nickname,
		PasswordHash: string(hash),
	}
	if err := l.svcCtx.Users.Create(l.ctx, &user); err != nil {
		return nil, err
	}
	return &types.RegisterResp{User: types.UserInfo{
		ID: user.ID, Nickname: user.Nickname, Email: user.Email,
	}}, nil
}
