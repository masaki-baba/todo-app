package controllers

import (
	"net/http"
	"strconv"
	"time"
	"todoapp/config"
	"todoapp/middleware"
	"todoapp/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// TaskController タスク関連のコントローラー
type TaskController struct{}

// NewTaskController TaskControllerのコンストラクタ
func NewTaskController() *TaskController {
	return &TaskController{}
}

// GetTasks タスク一覧取得
func (tc *TaskController) GetTasks(c *gin.Context) {
	userID, exists := middleware.GetCurrentUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "認証が必要です",
		})
		return
	}

	// フィルタリングパラメータの取得
	var filter models.TaskFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "クエリパラメータが無効です",
			"details": err.Error(),
		})
		return
	}

	// デフォルト値の設定
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.Limit <= 0 || filter.Limit > 100 {
		filter.Limit = 20
	}
	if filter.SortBy == "" {
		filter.SortBy = "created_at"
	}
	if filter.Order == "" {
		filter.Order = "desc"
	}

	// クエリの構築
	query := config.DB.Where("user_id = ?", userID)

	// 親タスクのみを取得（サブタスクは除外）
	query = query.Where("parent_id IS NULL")

	// ステータスフィルタ
	if filter.Status == "completed" {
		query = query.Where("is_completed = ?", 1)
	} else if filter.Status == "pending" {
		query = query.Where("is_completed = ?", 0)
	}

	// 優先度フィルタ
	if filter.Priority != "" && filter.Priority != "all" {
		query = query.Where("priority = ?", filter.Priority)
	}

	// 期限日フィルタ
	if filter.DueDate != "" && filter.DueDate != "all" {
		now := time.Now()
		today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		
		switch filter.DueDate {
		case "today":
			tomorrow := today.Add(24 * time.Hour)
			query = query.Where("due_date >= ? AND due_date < ?", today, tomorrow)
		case "week":
			weekLater := today.Add(7 * 24 * time.Hour)
			query = query.Where("due_date >= ? AND due_date <= ?", today, weekLater)
		case "overdue":
			query = query.Where("due_date < ? AND is_completed = ?", today, 0)
		}
	}

	// 検索フィルタ
	if filter.Search != "" {
		searchTerm := "%" + filter.Search + "%"
		query = query.Where("title LIKE ? OR description LIKE ?", searchTerm, searchTerm)
	}

	// 総件数の取得
	var total int64
	query.Model(&models.Task{}).Count(&total)

	// ソート
	orderBy := filter.SortBy + " " + filter.Order
	query = query.Order(orderBy)

	// ページネーション
	offset := (filter.Page - 1) * filter.Limit
	query = query.Offset(offset).Limit(filter.Limit)

	// 子タスクも含めて取得
	query = query.Preload("Children")

	// タスクの取得
	var tasks []models.Task
	if err := query.Find(&tasks).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "タスクの取得に失敗しました",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"tasks": models.ToResponseList(tasks),
		"pagination": gin.H{
			"current_page": filter.Page,
			"per_page":     filter.Limit,
			"total":        total,
			"total_pages":  (total + int64(filter.Limit) - 1) / int64(filter.Limit),
		},
	})
}

// GetTask タスク詳細取得
func (tc *TaskController) GetTask(c *gin.Context) {
	userID, exists := middleware.GetCurrentUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "認証が必要です",
		})
		return
	}

	taskID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "無効なタスクIDです",
		})
		return
	}

	var task models.Task
	if err := config.DB.Where("id = ? AND user_id = ?", taskID, userID).
		Preload("Children").
		First(&task).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "タスクが見つかりません",
			})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "タスクの取得に失敗しました",
			})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"task": task.ToResponse(),
	})
}

// CreateTask タスク作成
func (tc *TaskController) CreateTask(c *gin.Context) {
	userID, exists := middleware.GetCurrentUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "認証が必要です",
		})
		return
	}

	var req models.TaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "入力データが無効です",
			"details": err.Error(),
		})
		return
	}

	// 親タスクの存在確認（サブタスクの場合）
	if req.ParentID != nil {
		var parentTask models.Task
		if err := config.DB.Where("id = ? AND user_id = ?", *req.ParentID, userID).First(&parentTask).Error; err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "指定された親タスクが見つかりません",
			})
			return
		}

		// 親タスクが既にサブタスクでないことを確認
		if parentTask.ParentID != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "サブタスクの下にさらにサブタスクを作成することはできません",
			})
			return
		}
	}

	// 新しいタスクの作成
	task := models.Task{
		Title:       req.Title,
		Description: req.Description,
		Priority:    req.Priority,
		DueDate:     req.DueDate,
		ParentID:    req.ParentID,
		UserID:      userID,
	}

	if err := config.DB.Create(&task).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "タスクの作成に失敗しました",
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "タスクを作成しました",
		"task":    task.ToResponse(),
	})
}

// UpdateTask タスク更新
func (tc *TaskController) UpdateTask(c *gin.Context) {
	userID, exists := middleware.GetCurrentUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "認証が必要です",
		})
		return
	}

	taskID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "無効なタスクIDです",
		})
		return
	}

	var req models.TaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "入力データが無効です",
			"details": err.Error(),
		})
		return
	}

	// タスクの取得
	var task models.Task
	if err := config.DB.Where("id = ? AND user_id = ?", taskID, userID).First(&task).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "タスクが見つかりません",
			})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "タスクの取得に失敗しました",
			})
		}
		return
	}

	// タスクの更新
	task.Title = req.Title
	task.Description = req.Description
	task.Priority = req.Priority
	task.DueDate = req.DueDate

	if err := config.DB.Save(&task).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "タスクの更新に失敗しました",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "タスクを更新しました",
		"task":    task.ToResponse(),
	})
}

// ToggleTask タスク完了状態切り替え
func (tc *TaskController) ToggleTask(c *gin.Context) {
	userID, exists := middleware.GetCurrentUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "認証が必要です",
		})
		return
	}

	taskID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "無効なタスクIDです",
		})
		return
	}

	// タスクの取得
	var task models.Task
	if err := config.DB.Where("id = ? AND user_id = ?", taskID, userID).First(&task).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "タスクが見つかりません",
			})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "タスクの取得に失敗しました",
			})
		}
		return
	}

	// 完了状態を切り替え
	if task.IsCompleted == 1 {
		task.IsCompleted = 0
	} else {
		task.IsCompleted = 1
	}

	if err := config.DB.Save(&task).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "タスクの更新に失敗しました",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "タスクの状態を更新しました",
		"task":    task.ToResponse(),
	})
}

// DeleteTask タスク削除
func (tc *TaskController) DeleteTask(c *gin.Context) {
	userID, exists := middleware.GetCurrentUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "認証が必要です",
		})
		return
	}

	taskID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "無効なタスクIDです",
		})
		return
	}

	// タスクの取得
	var task models.Task
	if err := config.DB.Where("id = ? AND user_id = ?", taskID, userID).First(&task).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "タスクが見つかりません",
			})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "タスクの取得に失敗しました",
			})
		}
		return
	}

	// 子タスクも含めて削除
	if err := config.DB.Where("parent_id = ?", taskID).Delete(&models.Task{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "子タスクの削除に失敗しました",
		})
		return
	}

	// 親タスクの削除
	if err := config.DB.Delete(&task).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "タスクの削除に失敗しました",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "タスクを削除しました",
	})
}

// GetTaskStats タスク統計取得
func (tc *TaskController) GetTaskStats(c *gin.Context) {
	userID, exists := middleware.GetCurrentUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "認証が必要です",
		})
		return
	}

	var stats models.TaskStats

	// 総タスク数
	config.DB.Model(&models.Task{}).Where("user_id = ?", userID).Count(&stats.Total)

	// 完了タスク数
	config.DB.Model(&models.Task{}).Where("user_id = ? AND is_completed = ?", userID, 1).Count(&stats.Completed)

	// 未完了タスク数
	config.DB.Model(&models.Task{}).Where("user_id = ? AND is_completed = ?", userID, 0).Count(&stats.Pending)

	// 期限切れタスク数
	now := time.Now()
	config.DB.Model(&models.Task{}).Where("user_id = ? AND is_completed = ? AND due_date < ?", userID, 0, now).Count(&stats.Overdue)

	c.JSON(http.StatusOK, gin.H{
		"stats": stats,
	})
}
