// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package auth

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
	"golang.org/x/crypto/bcrypt"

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
	user, err := l.svcCtx.Users.GetByEmail(l.ctx, strings.TrimSpace(req.Email))
	if err != nil {
		return nil, err
	}
	if user == nil || bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)) != nil {
		return nil, apperr.BadRequest("邮箱或密码错误")
	}
	token, err := session.NewToken()
	if err != nil {
		return nil, fmt.Errorf("generate session token: %w", err)
	}
	if err := l.svcCtx.Sessions.Create(l.ctx, &model.Session{
		UserID:    user.ID,
		TokenHash: session.HashToken(token),
		ExpiresAt: time.Now().Add(session.SessionTTL),
	}); err != nil {
		return nil, fmt.Errorf("create session: %w", err)
	}
	return &types.LoginResp{
		Token: token,
		User:  types.UserInfo{ID: user.ID, Nickname: user.Nickname, Email: user.Email},
	}, nil
}
