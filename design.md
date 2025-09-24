# TODO管理アプリ Web版 技術仕様書（Go + Vue 3）

## 0. ディレクトリ構造

```
Dev/toDoApp/
├── frontend/                    # Vue 3フロントエンド
│   ├── public/
│   │   └── favicon.ico
│   ├── src/
│   │   ├── assets/
│   │   │   └── styles/
│   │   │       ├── main.scss
│   │   │       ├── _variables.scss
│   │   │       ├── _mixins.scss
│   │   │       ├── _reset.scss
│   │   │       ├── base/
│   │   │       │   ├── _typography.scss
│   │   │       │   └── _layout.scss
│   │   │       ├── components/
│   │   │       │   ├── _buttons.scss
│   │   │       │   ├── _inputs.scss
│   │   │       │   ├── _modals.scss
│   │   │       │   └── _cards.scss
│   │   │       └── pages/
│   │   │           ├── _login.scss
│   │   │           ├── _task-list.scss
│   │   │           └── _settings.scss
│   │   ├── components/
│   │   │   ├── layout/
│   │   │   │   ├── AppHeader.vue
│   │   │   │   └── AppSidebar.vue
│   │   │   ├── task/
│   │   │   │   ├── TaskList.vue
│   │   │   │   ├── TaskItem.vue
│   │   │   │   ├── TaskDetailModal.vue
│   │   │   │   └── TaskForm.vue
│   │   │   └── common/
│   │   │       ├── BaseButton.vue
│   │   │       ├── BaseInput.vue
│   │   │       ├── BaseModal.vue
│   │   │       └── LoadingSpinner.vue
│   │   ├── views/
│   │   │   ├── LoginView.vue
│   │   │   ├── TaskListView.vue
│   │   │   └── SettingsView.vue
│   │   ├── stores/
│   │   │   ├── auth.js
│   │   │   └── task.js
│   │   ├── router/
│   │   │   └── index.js
│   │   ├── services/
│   │   │   └── api.js
│   │   ├── utils/
│   │   │   └── helpers.js
│   │   ├── App.vue
│   │   └── main.js
│   ├── index.html
│   ├── package.json
│   ├── vite.config.js
│   └── .env
│
└── backend/                     # Go バックエンド
    ├── cmd/
    │   └── api/
    │       └── main.go          # エントリーポイント
    ├── internal/
    │   ├── config/
    │   │   └── database.go      # DB接続設定
    │   ├── models/
    │   │   ├── user.go          # Userモデル
    │   │   └── task.go          # Taskモデル
    │   ├── controllers/
    │   │   ├── auth.go          # 認証コントローラー
    │   │   └── task.go          # タスクコントローラー
    │   ├── middlewares/
    │   │   └── auth.go          # JWT認証ミドルウェア
    │   ├── routes/
    │   │   └── routes.go        # ルーティング定義
    │   └── utils/
    │       └── jwt.go           # JWTユーティリティ
    ├── go.mod                   # 依存関係管理
    ├── go.sum                   # 依存関係チェックサム
    ├── .env                     # 環境変数
    └── todo.db                  # SQLiteデータベース（開発用）
```

---

## 1. システム概要

### 1.1 基本情報
- **プロジェクト名**: TODO管理アプリ（Web版）
- **フロントエンド**: Vue 3 (Composition API) + SCSS
- **バックエンド**: Go + Gin + GORM
- **状態管理**: Pinia
- **ルーティング**: Vue Router
- **データベース**: SQLite（開発）/ PostgreSQL（本番想定）
- **認証方式**: JWT (JSON Web Token)
- **将来対応**: iOS版（データ同期予定）

### 1.2 画面構成
1. ログイン画面
2. タスクリスト画面（メイン）
3. 設定画面
4. タスク詳細モーダル

---

## 2. データ構造設計

### 2.1 Userモデル（Go）

```go
// backend/internal/models/user.go
type User struct {
    ID        uint      `gorm:"primaryKey" json:"id"`
    Email     string    `gorm:"unique;not null" json:"email" binding:"required,email"`
    Password  string    `gorm:"not null" json:"-"` // JSONに含めない
    Name      string    `gorm:"not null" json:"name" binding:"required"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}
```

**データベーステーブル: users**

| カラム名 | 型 | 制約 | 説明 |
|---------|-----|------|------|
| id | INTEGER | PRIMARY KEY | ユーザーID |
| email | VARCHAR | UNIQUE, NOT NULL | メールアドレス |
| password | VARCHAR | NOT NULL | ハッシュ化されたパスワード |
| name | VARCHAR | NOT NULL | ユーザー名 |
| created_at | TIMESTAMP | | 作成日時 |
| updated_at | TIMESTAMP | | 更新日時 |

### 2.2 Taskモデル（Go）

```go
// backend/internal/models/task.go
type Task struct {
    ID          uint       `gorm:"primaryKey" json:"id"`
    Title       string     `gorm:"not null" json:"title" binding:"required"`
    Description string     `json:"description"`
    DueDate     *time.Time `json:"due_date"` // nilを許容
    IsCompleted int        `gorm:"default:0" json:"is_completed"` // 0 or 1
    ParentID    *uint      `json:"parent_id"` // 親タスクID（nilの場合は親タスク）
    UserID      uint       `gorm:"not null;index" json:"user_id"`
    CreatedAt   time.Time  `json:"created_at"`
    UpdatedAt   time.Time  `json:"updated_at"`
    
    // リレーション
    User     User   `gorm:"foreignKey:UserID" json:"-"`
    Parent   *Task  `gorm:"foreignKey:ParentID" json:"-"`
    Children []Task `gorm:"foreignKey:ParentID" json:"children,omitempty"`
}
```

**データベーステーブル: tasks**

| カラム名 | 型 | 制約 | 説明 |
|---------|-----|------|------|
| id | INTEGER | PRIMARY KEY | タスクID |
| title | VARCHAR | NOT NULL | タスク名 |
| description | TEXT | | タスクの説明 |
| due_date | TIMESTAMP | NULL | 期日 |
| is_completed | INTEGER | DEFAULT 0 | 完了状態（0: 未完了, 1: 完了） |
| parent_id | INTEGER | NULL, FOREIGN KEY | 親タスクID |
| user_id | INTEGER | NOT NULL, FOREIGN KEY | ユーザーID |
| created_at | TIMESTAMP | | 作成日時 |
| updated_at | TIMESTAMP | | 更新日時 |

---

## 3. 親子タスクのチェック状態ロジック

### 3.1 基本ルール

**親タスクの完了条件:**
```
親タスク.is_completed = 1 になる条件:
  - 親タスク自身がチェックされた
  OR
  - すべての子タスクのis_completed === 1
```

**子タスクの完了条件:**
```
子タスク.is_completed = 1 になる条件:
  - 子タスク自身がチェックされた
  OR
  - 親タスクのis_completed === 1
```

### 3.2 Go実装（チェック連鎖ロジック）

```go
// backend/internal/controllers/task.go

// タスクの完了状態をトグル
func ToggleTaskComplete(c *gin.Context) {
    taskID, _ := strconv.Atoi(c.Param("id"))
    userID := c.GetUint("user_id")
    
    var task models.Task
    if err := config.DB.Where("id = ? AND user_id = ?", taskID, userID).First(&task).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "タスクが見つかりません"})
        return
    }
    
    // 完了状態を反転
    task.IsCompleted = 1 - task.IsCompleted
    
    updatedTasks := []models.Task{task}
    
    // 親タスクの場合：子タスクも同じ状態にする
    if task.ParentID == nil {
        var children []models.Task
        config.DB.Where("parent_id = ?", task.ID).Find(&children)
        
        for i := range children {
            children[i].IsCompleted = task.IsCompleted
            config.DB.Save(&children[i])
            updatedTasks = append(updatedTasks, children[i])
        }
    } else {
        // 子タスクの場合
        if task.IsCompleted == 0 {
            // 子タスクが未完了になった → 親も未完了にする
            var parent models.Task
            if err := config.DB.Where("id = ?", task.ParentID).First(&parent).Error; err == nil {
                parent.IsCompleted = 0
                config.DB.Save(&parent)
                updatedTasks = append(updatedTasks, parent)
            }
        } else {
            // 子タスクが完了になった → 全ての子が完了なら親も完了
            var siblings []models.Task
            config.DB.Where("parent_id = ?", task.ParentID).Find(&siblings)
            
            allCompleted := true
            for _, sibling := range siblings {
                if sibling.IsCompleted == 0 {
                    allCompleted = false
                    break
                }
            }
            
            if allCompleted {
                var parent models.Task
                if err := config.DB.Where("id = ?", task.ParentID).First(&parent).Error; err == nil {
                    parent.IsCompleted = 1
                    config.DB.Save(&parent)
                    updatedTasks = append(updatedTasks, parent)
                }
            }
        }
    }
    
    config.DB.Save(&task)
    
    c.JSON(http.StatusOK, gin.H{
        "success": true,
        "updated_tasks": updatedTasks,
    })
}
```

---

## 4. API設計（RESTful API）

### 4.1 認証API

#### POST /api/auth/register（サインアップ）

**Request:**
```json
{
  "email": "user@example.com",
  "password": "password123",
  "name": "田中太郎"
}
```

**Response (成功):**
```json
{
  "success": true,
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "user": {
    "id": 1,
    "email": "user@example.com",
    "name": "田中太郎"
  }
}
```

**Response (失敗):**
```json
{
  "error": "このメールアドレスは既に登録されています"
}
```

#### POST /api/auth/login（ログイン）

**Request:**
```json
{
  "email": "user@example.com",
  "password": "password123"
}
```

**Response (成功):**
```json
{
  "success": true,
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "user": {
    "id": 1,
    "email": "user@example.com",
    "name": "田中太郎"
  }
}
```

### 4.2 タスクAPI

#### GET /api/tasks（タスク一覧取得）

**Headers:**
```
Authorization: Bearer <token>
```

**Response:**
```json
{
  "success": true,
  "tasks": [
    {
      "id": 1,
      "title": "プロジェクトA",
      "description": "",
      "due_date": "2025-10-01T00:00:00Z",
      "is_completed": 0,
      "parent_id": null,
      "user_id": 1,
      "created_at": "2025-09-24T10:00:00Z",
      "updated_at": "2025-09-24T10:00:00Z",
      "children": [
        {
          "id": 2,
          "title": "設計書作成",
          "description": "画面設計とDB設計",
          "due_date": "2025-09-28T00:00:00Z",
          "is_completed": 0,
          "parent_id": 1,
          "user_id": 1,
          "created_at": "2025-09-24T10:05:00Z",
          "updated_at": "2025-09-24T10:05:00Z"
        }
      ]
    }
  ]
}
```

#### POST /api/tasks（タスク作成）

**Request:**
```json
{
  "title": "新しいタスク",
  "description": "タスクの説明",
  "due_date": "2025-09-30T00:00:00Z",
  "parent_id": null
}
```

**Response:**
```json
{
  "success": true,
  "task": {
    "id": 3,
    "title": "新しいタスク",
    "description": "タスクの説明",
    "due_date": "2025-09-30T00:00:00Z",
    "is_completed": 0,
    "parent_id": null,
    "user_id": 1,
    "created_at": "2025-09-24T11:00:00Z",
    "updated_at": "2025-09-24T11:00:00Z"
  }
}
```

#### PUT /api/tasks/:id（タスク更新）

**Request:**
```json
{
  "title": "更新されたタスク名",
  "description": "更新された説明",
  "due_date": "2025-10-05T00:00:00Z"
}
```

#### DELETE /api/tasks/:id（タスク削除）

**Response:**
```json
{
  "success": true,
  "deleted_task_ids": [1, 2, 3]
}
```

#### PATCH /api/tasks/:id/toggle（完了状態トグル）

**Response:**
```json
{
  "success": true,
  "updated_tasks": [
    {
      "id": 1,
      "is_completed": 1
    },
    {
      "id": 2,
      "is_completed": 1
    }
  ]
}
```

---

## 5. バックエンド（Go）実装詳細

### 5.1 必要なパッケージ

```bash
# Ginフレームワーク
go get -u github.com/gin-gonic/gin

# GORM（ORM）
go get -u gorm.io/gorm
go get -u gorm.io/driver/sqlite
go get -u gorm.io/driver/postgres  # 本番環境用

# JWT
go get -u github.com/golang-jwt/jwt/v5

# パスワードハッシュ化
go get -u golang.org/x/crypto/bcrypt

# 環境変数
go get -u github.com/joho/godotenv

# CORS
go get -u github.com/gin-contrib/cors
```

### 5.2 環境変数（.env）

```env
# Database
DB_DRIVER=sqlite
DB_SOURCE=todo.db

# JWT
JWT_SECRET=your-secret-key-change-this-in-production
JWT_EXPIRATION=24h

# Server
PORT=8080

# CORS
ALLOWED_ORIGINS=http://localhost:5173
```

### 5.3 メインエントリーポイント

```go
// backend/cmd/api/main.go
package main

import (
    "log"
    "os"
    
    "github.com/gin-gonic/gin"
    "github.com/gin-contrib/cors"
    "github.com/joho/godotenv"
    
    "todo-api/internal/config"
    "todo-api/internal/models"
    "todo-api/internal/routes"
)

func main() {
    // 環境変数読み込み
    if err := godotenv.Load(); err != nil {
        log.Println("Warning: .envファイルが見つかりません")
    }
    
    // データベース接続
    config.ConnectDatabase()
    
    // マイグレーション
    config.MigrateDatabase(&models.User{}, &models.Task{})
    
    // Ginエンジン作成
    router := gin.Default()
    
    // CORS設定
    router.Use(cors.New(cors.Config{
        AllowOrigins:     []string{os.Getenv("ALLOWED_ORIGINS")},
        AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE"},
        AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
        ExposeHeaders:    []string{"Content-Length"},
        AllowCredentials: true,
    }))
    
    // ルート設定
    routes.SetupRoutes(router)
    
    // サーバー起動
    port := os.Getenv("PORT")
    if port == "" {
        port = "8080"
    }
    
    log.Printf("サーバーを起動しています: http://localhost:%s", port)
    router.Run(":" + port)
}
```

### 5.4 ルーティング設定

```go
// backend/internal/routes/routes.go
package routes

import (
    "github.com/gin-gonic/gin"
    "todo-api/internal/controllers"
    "todo-api/internal/middlewares"
)

func SetupRoutes(router *gin.Engine) {
    api := router.Group("/api")
    {
        // 認証（認証不要）
        auth := api.Group("/auth")
        {
            auth.POST("/register", controllers.Register)
            auth.POST("/login", controllers.Login)
        }
        
        // タスク（認証必要）
        tasks := api.Group("/tasks")
        tasks.Use(middlewares.AuthMiddleware())
        {
            tasks.GET("", controllers.GetTasks)
            tasks.POST("", controllers.CreateTask)
            tasks.GET("/:id", controllers.GetTask)
            tasks.PUT("/:id", controllers.UpdateTask)
            tasks.DELETE("/:id", controllers.DeleteTask)
            tasks.PATCH("/:id/toggle", controllers.ToggleTaskComplete)
        }
    }
}
```

---

## 6. フロントエンド（Vue 3）実装詳細

### 6.1 API通信サービス

```javascript
// frontend/src/services/api.js
import axios from 'axios'

const API_BASE_URL = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080/api'

const apiClient = axios.create({
  baseURL: API_BASE_URL,
  headers: {
    'Content-Type': 'application/json'
  }
})

// リクエストインターセプター（トークン自動付与）
apiClient.interceptors.request.use(
  (config) => {
    const token = localStorage.getItem('auth_token')
    if (token) {
      config.headers.Authorization = `Bearer ${token}`
    }
    return config
  },
  (error) => {
    return Promise.reject(error)
  }
)

// レスポンスインターセプター（エラーハンドリング）
apiClient.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error.response?.status === 401) {
      // 認証エラー時はログアウト
      localStorage.removeItem('auth_token')
      window.location.href = '/login'
    }
    return Promise.reject(error)
  }
)

export default {
  // 認証
  auth: {
    register: (data) => apiClient.post('/auth/register', data),
    login: (data) => apiClient.post('/auth/login', data)
  },
  
  // タスク
  tasks: {
    getAll: () => apiClient.get('/tasks'),
    create: (data) => apiClient.post('/tasks', data),
    update: (id, data) => apiClient.put(`/tasks/${id}`, data),
    delete: (id) => apiClient.delete(`/tasks/${id}`),
    toggle: (id) => apiClient.patch(`/tasks/${id}/toggle`)
  }
}
```

### 6.2 Pinia Store（認証）

```javascript
// frontend/src/stores/auth.js
import { defineStore } from 'pinia'
import api from '@/services/api'

export const useAuthStore = defineStore('auth', {
  state: () => ({
    user: null,
    token: localStorage.getItem('auth_token') || null,
    isAuthenticated: !!localStorage.getItem('auth_token')
  }),
  
  actions: {
    async login(email, password) {
      try {
        const response = await api.auth.login({ email, password })
        this.token = response.data.token
        this.user = response.data.user
        this.isAuthenticated = true
        
        localStorage.setItem('auth_token', this.token)
        
        return { success: true }
      } catch (error) {
        return {
          success: false,
          error: error.response?.data?.error || 'ログインに失敗しました'
        }
      }
    },
    
    async register(email, password, name) {
      try {
        const response = await api.auth.register({ email, password, name })
        this.token = response.data.token
        this.user = response.data.user
        this.isAuthenticated = true
        
        localStorage.setItem('auth_token', this.token)
        
        return { success: true }
      } catch (error) {
        return {
          success: false,
          error: error.response?.data?.error || '登録に失敗しました'
        }
      }
    },
    
    logout() {
      this.user = null
      this.token = null
      this.isAuthenticated = false
      localStorage.removeItem('auth_token')
    }
  }
})
```

### 6.3 Pinia Store（タスク）

```javascript
// frontend/src/stores/task.js
import { defineStore } from 'pinia'
import api from '@/services/api'

export const useTaskStore = defineStore('task', {
  state: () => ({
    tasks: [],
    loading: false,
    error: null
  }),
  
  getters: {
    // 親タスクのみ取得
    rootTasks: (state) => {
      return state.tasks.filter(task => task.parent_id === null)
    },
    
    // 未完了タスク数
    incompleteCount: (state) => {
      return state.tasks.filter(task => task.is_completed === 0).length
    }
  },
  
  actions: {
    async fetchTasks() {
      this.loading = true
      try {
        const response = await api.tasks.getAll()
        this.tasks = response.data.tasks || []
        this.error = null
      } catch (error) {
        this.error = error.response?.data?.error || 'タスクの取得に失敗しました'
      } finally {
        this.loading = false
      }
    },
    
    async createTask(taskData) {
      try {
        const response = await api.tasks.create(taskData)
        this.tasks.push(response.data.task)
        return { success: true }
      } catch (error) {
        return {
          success: false,
          error: error.response?.data?.error || 'タスクの作成に失敗しました'
        }
      }
    },
    
    async updateTask(taskId, updates) {
      try {
        const response = await api.tasks.update(taskId, updates)
        const index = this.tasks.findIndex(t => t.id === taskId)
        if (index !== -1) {
          this.tasks[index] = response.data.task
        }
        return { success: true }
      } catch (error) {
        return {
          success: false,
          error: error.response?.data?.error || 'タスクの更新に失敗しました'
        }
      }
    },
    
    async deleteTask(taskId) {
      try {
        const response = await api.tasks.delete(taskId)
        const deletedIds = response.data.deleted_task_ids
        this.tasks = this.tasks.filter(t => !deletedIds.includes(t.id))
        return { success: true }
      } catch (error) {
        return {
          success: false,
          error: error.response?.data?.error || 'タスクの削除に失敗しました'
        }
      }
    },
    
    async toggleTaskComplete(taskId) {
      try {
        const response = await api.tasks.toggle(taskId)
        const updatedTasks = response.data.updated_tasks
        
        // 更新されたタスクをStoreに反映
        updatedTasks.forEach(updatedTask => {
          const index = this.tasks.findIndex(t => t.id === updatedTask.id)
          if (index !== -1) {
            this.tasks[index].is_completed = updatedTask.is_completed
          }
        })
        
        return { success: true }
      } catch (error) {
        return {
          success: false,
          error: error.response?.data?.error || '完了状態の更新に失敗しました'
        }
      }
    }
  }
})
```

---

## 7. 開発フェーズ

### Phase 1: バックエンド基盤構築
- ✅ Go環境構築
- ✅ データベース設定
- ✅ モデル定義
- ✅ 認証API実装
- ✅ タスクCRUD API実装

### Phase 2: フロントエンド基盤構築
- ✅ Vue 3環境構築
- ✅ SCSS設定
- ✅ ルーティング設定
- ✅ Pinia Store設定
- ✅ API通信サービス

### Phase 3: UI実装
- ✅ ログイン画面
- ✅ タスクリスト画面
- ✅ タスク詳細モーダル
- ✅ 設定画面

### Phase 4: 機能拡張
- ✅ フィルター機能
- ✅ 検索機能
- ✅ レスポンシブ対応

### Phase 5: デプロイ
- ✅ フロントエンド: Netlify
- ✅ バックエンド: Heroku / Railway / Render

---

## 8. 環境変数設定

### 8.1 バックエンド（.env）

```env
DB_DRIVER=sqlite
DB_SOURCE=todo.db
JWT_SECRET=your-secret-key-change-this
JWT_EXPIRATION=24h
PORT=8080
ALLOWED_ORIGINS=http://localhost:5173
```

### 8.2 フロントエンド（.env）

```env
VITE_API_BASE_URL=http://localhost:8080/api
```

---

## 9. ローカル開発の起動方法

### バックエンド起動

```bash
cd backend
go run cmd/api/main.go
# → http://localhost:8080 で起動
```

### フロントエンド起動

```bash
cd frontend
npm run dev
# → http://localhost:5173 で起動
```

---

以上が、Go + Vue 3でのTODO管理アプリの技術仕様書です。