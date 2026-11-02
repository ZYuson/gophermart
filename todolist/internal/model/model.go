package model

import "time"

type User struct {
	ID				uint64
	Email			string
	Nickname		string
	PasswordHash	string
	CreatedAt		time.Time
	UpdatedAt		time.Time
}

type Todo struct {
	ID			uint64
	UserID		uint64
	Title		string
	Content		string
	Completed	bool
	DueAt		*time.Time
	CreatedAt	time.Time
	UpdatedAt	time.Time
}

type Session struct {
	ID			uint64
	UserID		uint64
	TokenHash	string
	ExpiresAt	time.Time
	CreatedAt 	time.Time
}

func (User) TableName() string    { return "users" }
func (Todo) TableName() string    { return "todos" }
func (Session) TableName() string { return "sessions" }