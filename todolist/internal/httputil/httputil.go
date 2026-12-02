package httputil

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"

	"todolist/internal/apperr"
)

// Parse 解析 HTTP 请求参数；格式有误时直接写回 400 响应并返回 false。
func Parse[T any](w http.ResponseWriter, r *http.Request) (*T, bool) {
	var req T
	if err := httpx.Parse(r, &req); err != nil {
		httpx.ErrorCtx(r.Context(), w, apperr.BadRequest("请求参数格式不正确"))
		return nil, false
	}
	return &req, true
}

// Respond 统一写回 JSON 成功响应或交由全局错误处理器返回错误。
func Respond(w http.ResponseWriter, r *http.Request, resp any, err error) {
	if err != nil {
		httpx.ErrorCtx(r.Context(), w, err)
		return
	}
	httpx.OkJsonCtx(r.Context(), w, resp)
}
