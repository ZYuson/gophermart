package validate

import (
	"regexp"
	"strings"

	"todolist/internal/apperr"
)

var emailRe = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)

func Email(s string) (string, error) {
	s = strings.TrimSpace(s)
	if !emailRe.MatchString(s) {
		return "", apperr.BadRequest("邮箱格式不正确")
	}
	if len(s) > 255 { // 对应 users.email VARCHAR(255)
		return "", apperr.BadRequest("邮箱过长")
	}
	return s, nil
}

// Password 与 bcrypt 的上限保持一致（72 字节）。
func Password(s string) error {
	if len(s) < 8 || len(s) > 72 {
		return apperr.BadRequest("密码长度需要在 8~72 位之间")
	}
	return nil
}

// Nickname 返回 trim 之后的昵称，空昵称和超长昵称都在这里拦掉。
func Nickname(s string) (string, error) {
	s = strings.TrimSpace(s)
	if n := len([]rune(s)); n < 1 || n > 64 { // 对应 users.nickname VARCHAR(64)
		return "", apperr.BadRequest("昵称长度需要在 1~64 个字符之间")
	}
	return s, nil
}

// Title 返回 trim 之后的标题，空标题和超长标题都在这里拦掉，
// 不让它们变成数据库报错后的 500。
func Title(s string) (string, error) {
	t := strings.TrimSpace(s)
	n := len([]rune(t))
	if n < 1 || n > 255 { // 对应 todos.title VARCHAR(255)
		return "", apperr.BadRequest("标题长度需要在 1~255 个字符之间")
	}
	return t, nil
}