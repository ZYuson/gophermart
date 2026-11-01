// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package auth

import (
	"context"
	"errors"

	"github.com/zeromicro/go-zero/core/logx"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"todolist/internal/apperr"
	"todolist/internal/model"
	"todolist/internal/svc"
	"todolist/internal/types"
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
	if req.Email == "" || req.Nickname == "" {
		return nil, apperr.BadRequest("邮箱和昵称不能为空")
	}
	if len(req.Password) < 8 || len(req.Password) > 72 {
		return nil, apperr.BadRequest("密码长度需要在 8~72 位之间")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	user := model.User{
		Email:        req.Email,
		Nickname:     req.Nickname,
		PasswordHash: string(hash),
	}
	if err := l.svcCtx.DB.WithContext(l.ctx).Create(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, apperr.Conflict("该邮箱已注册")
		}
		return nil, err
	}
	return &types.RegisterResp{User: types.UserInfo{
		ID: user.ID, Nickname: user.Nickname, Email: user.Email,
	}}, nil
}
