// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package auth

import (
	"context"
	"errors"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"todolist/internal/apperr"
	"todolist/internal/model"
	"todolist/internal/session"
	"todolist/internal/svc"
	"todolist/internal/types"
)

type LoginLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginLogic {
	return &LoginLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *LoginLogic) Login(req *types.LoginReq) (*types.LoginResp, error) {
	var user model.User
	err := l.svcCtx.DB.WithContext(l.ctx).Where("email = ?", req.Email).Take(&user).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	// 邮箱不存在和密码错，对外给同一个提示
	if errors.Is(err, gorm.ErrRecordNotFound) ||
		bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)) != nil {
		return nil, apperr.BadRequest("邮箱或密码错误")
	}

	token, err := session.NewToken()
	if err != nil {
		return nil, err
	}
	if err := l.svcCtx.Sessions.Create(l.ctx, &model.Session{
		UserID:    user.ID,
		TokenHash: session.HashToken(token),
		ExpiresAt: time.Now().Add(session.SessionTTL),
	}); err != nil {
		return nil, err
	}
	return &types.LoginResp{
		Token: token,
		User:  types.UserInfo{ID: user.ID, Nickname: user.Nickname, Email: user.Email},
	}, nil
}
