// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package svc

import (
	"context"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest"
	"gorm.io/gorm"

	"todolist/internal/config"
	"todolist/internal/middleware"
	"todolist/internal/store"
)

type ServiceContext struct {
	Config   config.Config
	Users    *store.UserStore
	Todos    *store.TodoStore
	Sessions *store.SessionStore
	Auth     rest.Middleware

	db     *gorm.DB
	cancel context.CancelFunc
}

func NewServiceContext(c config.Config) *ServiceContext {
	db, err := store.Open(c.MySQL.DSN)
	logx.Must(err)

	sessions := store.NewSessionStore(db)
	bgCtx, cancel := context.WithCancel(context.Background())
	go sessions.StartCleanup(bgCtx, time.Hour)

	return &ServiceContext{
		Config:   c,
		Users:    store.NewUserStore(db),
		Todos:    store.NewTodoStore(db),
		Sessions: sessions,
		Auth:     middleware.Auth(sessions, c.SecureCookie),
		db:       db,
		cancel:   cancel,
	}
}

func (s *ServiceContext) Close() {
	if s.cancel != nil {
		s.cancel()
	}
	if s.db != nil {
		if sqlDB, err := s.db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	}
}
