// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package svc

import (
	"gorm.io/gorm"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest"

	"todolist/internal/config"
	"todolist/internal/middleware"
	"todolist/internal/store"

	
)

type ServiceContext struct {
	Config		config.Config
	DB 			*gorm.DB
	Users 		*store.UserStore
	Todos 		*store.TodoStore
	Sessions 	*store.SessionStore
	Auth		rest.Middleware
}

func NewServiceContext(c config.Config) *ServiceContext {
	db, err := store.Open(c.MySQL.DSN)
	logx.Must(err)
	sessions := store.NewSessionStore(db)
	return &ServiceContext{
		Config:		c,
		DB: 		db,
		Users:		store.NewUserStore(db),
		Todos:		store.NewTodoStore(db),
		Sessions:	sessions,
		Auth:		middleware.Auth(sessions),
	}
}
