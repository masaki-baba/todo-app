package routes

import (
	"todoapp/controllers"
	"todoapp/middleware"

	"github.com/gin-gonic/gin"
)

// SetupRoutes ルーティングの設定
func SetupRoutes() *gin.Engine {
	// Ginエンジンの作成
	r := gin.Default()

	// ミドルウェアの設定
	r.Use(middleware.CORSMiddleware())

	// コントローラーの初期化
	authController := controllers.NewAuthController()
	taskController := controllers.NewTaskController()

	// APIルートグループ
	api := r.Group("/api")
	{
		// 認証関連のルート（認証不要）
		auth := api.Group("/auth")
		{
			auth.POST("/register", authController.Register)
			auth.POST("/login", authController.Login)
			auth.POST("/logout", authController.Logout)
		}

		// 認証が必要なルート
		protected := api.Group("/")
		protected.Use(middleware.AuthMiddleware())
		{
			// ユーザー関連
			user := protected.Group("/user")
			{
				user.GET("/me", authController.Me)
				user.PUT("/profile", authController.UpdateProfile)
				user.PUT("/password", authController.ChangePassword)
			}

			// タスク関連
			tasks := protected.Group("/tasks")
			{
				tasks.GET("", taskController.GetTasks)
				tasks.POST("", taskController.CreateTask)
				tasks.GET("/stats", taskController.GetTaskStats)
				tasks.GET("/:id", taskController.GetTask)
				tasks.PUT("/:id", taskController.UpdateTask)
				tasks.PATCH("/:id/toggle", taskController.ToggleTask)
				tasks.DELETE("/:id", taskController.DeleteTask)
			}
		}
	}

	// ヘルスチェック用エンドポイント
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"message": "ToDoApp API is running",
		})
	})

	return r
}
