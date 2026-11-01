// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package user

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"todolist/internal/apperr"
	"todolist/internal/model"
	"todolist/internal/session"
	"todolist/internal/svc"
	"todolist/internal/types"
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
	if len(req.NewPassword) < 8 || len(req.NewPassword) > 72 {
		return nil, apperr.BadRequest("新密码长度需要在 8~72 位之间")
	}

	var user model.User
	err = l.svcCtx.DB.WithContext(l.ctx).Take(&user, userID).Error
	if err != nil {
		return nil, err
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.OldPassword)) != nil {
		return nil, apperr.BadRequest("原密码不正确")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// 改密码和踢掉所有设备必须一起成功
	err = l.svcCtx.DB.WithContext(l.ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.User{}).Where("id = ?", userID).
			Update("password_hash", string(hash)).Error; err != nil {
			return err
		}
		return tx.Where("user_id = ?", userID).Delete(&model.Session{}).Error
	})
	if err != nil {
		return nil, err
	}

	return &types.OkResp{Message: "密码已修改，请重新登录"}, nil
}
