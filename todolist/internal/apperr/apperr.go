package apperr

import (
	"context"
	"errors"
	"net/http"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest/httpx"
)

type Error struct {
	Status  int
	Message string
}

func (err *Error) Error() string {
	return err.Message
}

func BadRequest(message string) *Error {
	return &Error{
		Status:  http.StatusBadRequest,
		Message: message,
	}
}

func Unauthorized(message string) *Error {
	return &Error{
		Status:  http.StatusUnauthorized,
		Message: message,
	}
}

func NotFound(message string) *Error {
	return &Error{
		Status:  http.StatusNotFound,
		Message: message,
	}
}

func Conflict(message string) *Error {
	return &Error{
		Status:  http.StatusConflict,
		Message: message,
	}
}

func Register() {
	httpx.SetErrorHandlerCtx(func(ctx context.Context, err error) (int, any) {
		var e *Error
		if errors.As(err, &e) {
			return e.Status, map[string]string{"error": e.Message}
		}
		logx.WithContext(ctx).Errorf("internal error: %v", err)
		return http.StatusInternalServerError, map[string]string{"error": "internal server error"}
	})
}
