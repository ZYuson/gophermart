// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package user

import (
	"context"
	"errors"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"

	"todolist/internal/apperr"
	"todolist/internal/model"
	"todolist/internal/session"
	"todolist/internal/svc"
	"todolist/internal/types"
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
	if req.Email == "" || req.Nickname == "" {
		return nil, apperr.BadRequest("邮箱和昵称不能为空")
	}

	err = l.svcCtx.DB.WithContext(l.ctx).Model(&model.User{}).
		Where("id = ?", userID).
		Updates(map[string]any{
			"nickname": req.Nickname,
			"email":    req.Email,
		}).Error
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return nil, apperr.Conflict("邮箱已被其他账号使用")
	}
	if err != nil {
		return nil, err
	}

	return &types.UserInfo{ID: userID, Nickname: req.Nickname, Email: req.Email}, nil
}
