package validate

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"todolist/internal/apperr"
)

var emailRe = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)

func Email(s string) (string, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	if !emailRe.MatchString(s) {
		return "", apperr.BadRequest("邮箱格式不正确")
	}
	if len(s) > 255 {
		return "", apperr.BadRequest("邮箱过长")
	}
	return s, nil
}

func Password(s string) error {
	if len(s) < 8 || len(s) > 72 {
		return apperr.BadRequest("密码长度需要在 8~72 位之间")
	}
	return nil
}

func Nickname(s string) (string, error) {
	s = strings.TrimSpace(s)
	if n := utf8.RuneCountInString(s); n < 1 || n > 64 {
		return "", apperr.BadRequest("昵称长度需要在 1~64 个字符之间")
	}
	return s, nil
}

func Title(s string) (string, error) {
	t := strings.TrimSpace(s)
	if n := utf8.RuneCountInString(t); n < 1 || n > 255 {
		return "", apperr.BadRequest("标题长度需要在 1~255 个字符之间")
	}
	return t, nil
}

func Content(s string) error {
	if utf8.RuneCountInString(s) > 5000 {
		return apperr.BadRequest("内容长度不能超过 5000 个字符")
	}
	return nil
}
