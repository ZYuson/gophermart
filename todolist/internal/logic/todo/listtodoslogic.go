// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package todo

import (
	"context"
	"strings"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"

	"todolist/internal/apperr"
	"todolist/internal/model"
	"todolist/internal/session"
	"todolist/internal/svc"
	"todolist/internal/types"
)

var todoOrders = map[string]string{
	"created_desc": "created_at DESC, id DESC",
	"created_asc":  "created_at ASC, id ASC",
	"due_asc":      "due_at IS NULL, due_at ASC, id DESC",
	"title_asc":    "title ASC, id DESC",
}
type ListTodosLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListTodosLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListTodosLogic {
	return &ListTodosLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListTodosLogic) ListTodos(req *types.ListTodosReq) (*types.TodoListResp, error) {
	userID, err := session.RequireUserID(l.ctx)
	if err != nil {
		return nil, err
	}

	if err := normalizeListReq(req); err != nil { // 校验参数 + 补默认值
		return nil, err
	}

	// 第一段：数一共有多少条（分页要用）
	var total int64
	if err := l.filtered(userID, req).Count(&total).Error; err != nil {
		return nil, err
	}

	// 第二段：取当前页的数据
	var todos []model.Todo
	if err := l.filtered(userID, req).
		Order(todoOrders[req.Sort]). // 已经过白名单校验，才能这样取
		Offset((req.Page - 1) * req.PageSize).
		Limit(req.PageSize).
		Find(&todos).Error; err != nil {
		return nil, err
	}

	items := make([]types.TodoItem, 0, len(todos)) // 空列表序列化成 []，不是 null
	for _, t := range todos {
		items = append(items, toItem(t))
	}
	return &types.TodoListResp{
		Items:	  items,
		Total:	  total,
		Page: 	  req.Page,
		PageSize: req.PageSize,
		}, nil
}

// filtered 每次调用都新建一个查询：Count 和 Find 各用各的，互不污染。
func (l *ListTodosLogic) filtered(userID uint64, req *types.ListTodosReq) *gorm.DB {
	q := l.svcCtx.DB.WithContext(l.ctx).
		Model(&model.Todo{}).
		Where("user_id = ?", userID) // 数据隔离永远放在第一个条件

	switch req.Status {
	case "active":
		q = q.Where("completed = ?", false)
	case "completed":
		q = q.Where("completed = ?", true)
	}

	if kw := strings.TrimSpace(req.Keyword); kw != "" {
		like := "%" + kw + "%"
		q = q.Where("title LIKE ? OR content LIKE ?", like, like)
	}
	return q
}

func normalizeListReq(req *types.ListTodosReq) error {
	if req.Status == "" {
		req.Status = "all"
	}
	if req.Sort == "" {
		req.Sort = "created_desc"
	}

	if req.Status != "all" && req.Status != "active" && req.Status != "completed" {
		return apperr.BadRequest("status 只能是 all、active 或 completed")
	}
	if _, ok := todoOrders[req.Sort]; !ok {
		return apperr.BadRequest("sort 只能是 created_desc、created_asc、due_asc 或 title_asc")
	}

	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 {
		req.PageSize = 10
	}
	if req.PageSize > 50 { // 防止一次拉太多
		req.PageSize = 50
	}
	return nil
}