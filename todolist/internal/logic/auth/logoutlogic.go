// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package auth

import (
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/core/logx"

	"todolist/internal/session"
	"todolist/internal/svc"
	"todolist/internal/types"
)

type LogoutLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewLogoutLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LogoutLogic {
	return &LogoutLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *LogoutLogic) Logout(token string) (*types.OkResp, error) {
	if token != "" {
		if err := l.svcCtx.Sessions.Delete(l.ctx, session.HashToken(token)); err != nil {
			return nil, fmt.Errorf("delete session: %w", err)
		}
	}
	return &types.OkResp{Message: "已退出"}, nil
}
