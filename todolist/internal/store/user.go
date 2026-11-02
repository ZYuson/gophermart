package store

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"todolist/internal/apperr"
	"todolist/internal/model"
)

type UserStore struct {
	db *gorm.DB
}

func NewUserStore(db *gorm.DB) *UserStore { return &UserStore{db: db} }

func (s *UserStore) Create(ctx context.Context, u *model.User) error {
	err := s.db.WithContext(ctx).Create(u).Error
	if errors.Is(err, gorm.ErrDuplicatedKey) { // 依赖 store.Open 里的 TranslateError
		return apperr.Conflict("该邮箱已注册")
	}
	if err != nil {
		return fmt.Errorf("create user: %w", err)
	}
	return nil
}

// GetByEmail 查不到时返回 (nil, nil)：登录逻辑要自己决定对外怎么说，
// 避免“邮箱不存在”和“密码错误”给出不同提示。
func (s *UserStore) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	var u model.User
	err := s.db.WithContext(ctx).Where("email = ?", email).Take(&u).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find user by email: %w", err)
	}
	return &u, nil
}

func (s *UserStore) GetByID(ctx context.Context, id uint64) (*model.User, error) {
	var u model.User
	err := s.db.WithContext(ctx).Take(&u, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.NotFound("用户不存在")
	}
	if err != nil {
		return nil, fmt.Errorf("find user %d: %w", id, err)
	}
	return &u, nil
}

func (s *UserStore) UpdateProfile(ctx context.Context, id uint64, nickname, email string) error {
	err := s.db.WithContext(ctx).Model(&model.User{}).Where("id = ?", id).
		Updates(map[string]any{"nickname": nickname, "email": email}).Error
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return apperr.Conflict("邮箱已被其他账号使用")
	}
	if err != nil {
		return fmt.Errorf("update user %d: %w", id, err)
	}
	return nil
}

// UpdatePassword 改密码和踢掉所有会话必须一起成功。
func (s *UserStore) UpdatePassword(ctx context.Context, id uint64, hash string) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.User{}).Where("id = ?", id).
			Update("password_hash", hash).Error; err != nil {
			return fmt.Errorf("update password: %w", err)
		}
		return tx.Where("user_id = ?", id).Delete(&model.Session{}).Error
	})
}