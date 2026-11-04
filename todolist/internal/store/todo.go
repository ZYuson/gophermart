package store

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"

	"todolist/internal/apperr"
	"todolist/internal/model"
)

// TodoStore 是待办表唯一的数据入口。
// 所有方法都要求带 userID：别人的数据在这里等同于“不存在”。
type TodoStore struct {
	db *gorm.DB
}

func NewTodoStore(db *gorm.DB) *TodoStore { return &TodoStore{db: db} }

var errTodoNotFound = apperr.NotFound("待办不存在")

// todoOrders 是排序白名单：只有这里的 key 会被拼进 ORDER BY。
var todoOrders = map[string]string{
	"created_desc": "created_at DESC, id DESC",
	"created_asc":  "created_at ASC, id ASC",
	"due_asc":      "due_at IS NULL, due_at ASC, id DESC",
	"title_asc":    "title ASC, id DESC",
}

type TodoFilter struct {
	UserID   uint64
	Status   string
	Keyword  string
	Sort     string
	Page     int
	PageSize int
}

// Normalize 校验筛选参数并补默认值。
// 必须由调用方在 List 之前调用：响应里要回显补过默认值的 Page / PageSize。
func (f *TodoFilter) Normalize() error {
	if f.Status == "" {
		f.Status = "all"
	}
	if f.Sort == "" {
		f.Sort = "created_desc"
	}
	if f.Status != "all" && f.Status != "active" && f.Status != "completed" {
		return apperr.BadRequest("status 只能是 all、active 或 completed")
	}
	if _, ok := todoOrders[f.Sort]; !ok {
		return apperr.BadRequest("sort 只能是 created_desc、created_asc、due_asc 或 title_asc")
	}
	if f.Page < 1 {
		f.Page = 1
	}
	if f.PageSize < 1 {
		f.PageSize = 10
	}
	if f.PageSize > 50 {
		f.PageSize = 50
	}
	return nil
}

func (s *TodoStore) List(ctx context.Context, f TodoFilter) ([]model.Todo, int64, error) {
	var total int64
	if err := s.filtered(ctx, f).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count todos: %w", err)
	}

	var todos []model.Todo
	err := s.filtered(ctx, f).
		Order(todoOrders[f.Sort]). // 已过白名单，可以安全拼接
		Offset((f.Page - 1) * f.PageSize).
		Limit(f.PageSize).
		Find(&todos).Error
	if err != nil {
		return nil, 0, fmt.Errorf("list todos: %w", err)
	}
	return todos, total, nil
}

// filtered 每次新建一个查询：Count 和 Find 各用各的，互不污染。
func (s *TodoStore) filtered(ctx context.Context, f TodoFilter) *gorm.DB {
	q := s.db.WithContext(ctx).Model(&model.Todo{}).Where("user_id = ?", f.UserID)
	switch f.Status {
	case "active":
		q = q.Where("completed = ?", false)
	case "completed":
		q = q.Where("completed = ?", true)
	}
	if kw := strings.TrimSpace(f.Keyword); kw != "" {
		like := "%" + kw + "%"
		q = q.Where("title LIKE ? OR content LIKE ?", like, like)
	}
	return q
}

func (s *TodoStore) Get(ctx context.Context, userID, id uint64) (*model.Todo, error) {
	var t model.Todo
	err := s.db.WithContext(ctx).
		Where("id = ? AND user_id = ?", id, userID).
		Take(&t).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errTodoNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get todo %d: %w", id, err)
	}
	return &t, nil
}

func (s *TodoStore) Create(ctx context.Context, t *model.Todo) error {
	if err := s.db.WithContext(ctx).Create(t).Error; err != nil {
		return fmt.Errorf("create todo: %w", err)
	}
	return nil
}

type TodoPatch struct {
	Title     string
	Content   string
	Completed bool
	DueAt     *time.Time
}

// Update 返回更新后的完整记录。
// 用 map 而不是结构体：只有 map 才能把 completed=false、due_at=NULL 写进去。
func (s *TodoStore) Update(ctx context.Context, userID, id uint64, p TodoPatch) (*model.Todo, error) {
	err := s.db.WithContext(ctx).Model(&model.Todo{}).
		Where("id = ? AND user_id = ?", id, userID).
		Updates(map[string]any{
			"title":     p.Title,
			"content":   p.Content,
			"completed": p.Completed,
			"due_at":    p.DueAt,
		}).Error
	if err != nil {
		return nil, fmt.Errorf("update todo %d: %w", id, err)
	}
	// 更新影响 0 行时这里会返回“待办不存在”，正好覆盖“越权改别人的”这种情况
	return s.Get(ctx, userID, id)
}

func (s *TodoStore) Delete(ctx context.Context, userID, id uint64) error {
	tx := s.db.WithContext(ctx).
		Where("id = ? AND user_id = ?", id, userID).
		Delete(&model.Todo{})
	if tx.Error != nil {
		return fmt.Errorf("delete todo %d: %w", id, tx.Error)
	}
	if tx.RowsAffected == 0 {
		return errTodoNotFound
	}
	return nil
}