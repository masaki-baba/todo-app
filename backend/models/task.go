package models

import (
	"time"
	"gorm.io/gorm"
)

// Task タスクモデル
type Task struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	Title       string         `json:"title" gorm:"not null"`
	Description string         `json:"description"`
	IsCompleted int            `json:"is_completed" gorm:"default:0"` // 0: 未完了, 1: 完了
	Priority    string         `json:"priority" gorm:"default:'medium'"` // low, medium, high
	DueDate     *time.Time     `json:"due_date"`
	UserID      uint           `json:"user_id" gorm:"not null"`
	ParentID    *uint          `json:"parent_id"` // サブタスク用
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"` // ソフトデリート

	// リレーション
	User     User   `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Parent   *Task  `json:"parent,omitempty" gorm:"foreignKey:ParentID"`
	Children []Task `json:"children,omitempty" gorm:"foreignKey:ParentID"`
}

// TaskRequest タスク作成・更新リクエスト用構造体
type TaskRequest struct {
	Title       string     `json:"title" binding:"required,min=1,max=255"`
	Description string     `json:"description" binding:"max=1000"`
	Priority    string     `json:"priority" binding:"omitempty,oneof=low medium high"`
	DueDate     *time.Time `json:"due_date"`
	ParentID    *uint      `json:"parent_id"`
}

// TaskResponse タスクレスポンス用構造体
type TaskResponse struct {
	ID          uint           `json:"id"`
	Title       string         `json:"title"`
	Description string         `json:"description"`
	IsCompleted int            `json:"is_completed"`
	Priority    string         `json:"priority"`
	DueDate     *time.Time     `json:"due_date"`
	UserID      uint           `json:"user_id"`
	ParentID    *uint          `json:"parent_id"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	Children    []TaskResponse `json:"children,omitempty"`
}

// TaskFilter タスクフィルタリング用構造体
type TaskFilter struct {
	Status   string `form:"status"`   // all, pending, completed
	Priority string `form:"priority"` // all, low, medium, high
	DueDate  string `form:"due_date"` // all, today, week, overdue
	Search   string `form:"search"`   // タイトル・説明での検索
	Page     int    `form:"page"`     // ページ番号
	Limit    int    `form:"limit"`    // 1ページあたりの件数
	SortBy   string `form:"sort_by"`  // created_at, due_date, priority, title
	Order    string `form:"order"`    // asc, desc
}

// TaskStats タスク統計用構造体
type TaskStats struct {
	Total     int64 `json:"total"`
	Completed int64 `json:"completed"`
	Pending   int64 `json:"pending"`
	Overdue   int64 `json:"overdue"`
}

// ToggleTaskRequest タスク完了状態切り替えリクエスト用構造体
type ToggleTaskRequest struct {
	IsCompleted int `json:"is_completed" binding:"oneof=0 1"`
}

// BeforeCreate GORM フック - タスク作成前の処理
func (t *Task) BeforeCreate(tx *gorm.DB) error {
	// デフォルト値の設定
	if t.Priority == "" {
		t.Priority = "medium"
	}
	return nil
}

// IsOverdue 期限切れかどうかを判定
func (t *Task) IsOverdue() bool {
	if t.DueDate == nil || t.IsCompleted == 1 {
		return false
	}
	return t.DueDate.Before(time.Now())
}

// CanHaveChildren 子タスクを持てるかどうかを判定
func (t *Task) CanHaveChildren() bool {
	return t.ParentID == nil // 親タスクのみ子タスクを持てる
}

// ToResponse タスク情報をレスポンス用構造体に変換
func (t *Task) ToResponse() TaskResponse {
	response := TaskResponse{
		ID:          t.ID,
		Title:       t.Title,
		Description: t.Description,
		IsCompleted: t.IsCompleted,
		Priority:    t.Priority,
		DueDate:     t.DueDate,
		UserID:      t.UserID,
		ParentID:    t.ParentID,
		CreatedAt:   t.CreatedAt,
		UpdatedAt:   t.UpdatedAt,
	}

	// 子タスクがある場合は変換
	if len(t.Children) > 0 {
		response.Children = make([]TaskResponse, len(t.Children))
		for i, child := range t.Children {
			response.Children[i] = child.ToResponse()
		}
	}

	return response
}

// ToResponseList タスクリストをレスポンス用構造体リストに変換
func ToResponseList(tasks []Task) []TaskResponse {
	responses := make([]TaskResponse, len(tasks))
	for i, task := range tasks {
		responses[i] = task.ToResponse()
	}
	return responses
}
