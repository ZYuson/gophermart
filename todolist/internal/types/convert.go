package types

import "todolist/internal/model"

func ToUserInfo(u model.User) UserInfo {
	return UserInfo{
		ID:       u.ID,
		Nickname: u.Nickname,
		Email:    u.Email,
	}
}
