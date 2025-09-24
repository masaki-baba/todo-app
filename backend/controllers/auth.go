package controllers

import (
	"net/http"
	"todoapp/config"
	"todoapp/middleware"
	"todoapp/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// AuthController 認証関連のコントローラー
type AuthController struct{}

// NewAuthController AuthControllerのコンストラクタ
func NewAuthController() *AuthController {
	return &AuthController{}
}

// Register ユーザー登録
func (ac *AuthController) Register(c *gin.Context) {
	var req models.UserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "入力データが無効です",
			"details": err.Error(),
		})
		return
	}

	// メールアドレスの重複チェック
	var existingUser models.User
	if err := config.DB.Where("email = ?", req.Email).First(&existingUser).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{
			"error": "このメールアドレスは既に登録されています",
		})
		return
	}

	// 新しいユーザーの作成
	user := models.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: req.Password, // BeforeCreateフックでハッシュ化される
	}

	if err := config.DB.Create(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "ユーザーの作成に失敗しました",
		})
		return
	}

	// JWTトークンの生成
	token, err := middleware.GenerateJWT(user, false)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "認証トークンの生成に失敗しました",
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "ユーザー登録が完了しました",
		"user":    user.ToResponse(),
		"token":   token,
	})
}

// Login ログイン
func (ac *AuthController) Login(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "入力データが無効です",
			"details": err.Error(),
		})
		return
	}

	// ユーザーの検索
	var user models.User
	if err := config.DB.Where("email = ?", req.Email).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "メールアドレスまたはパスワードが間違っています",
			})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "ログイン処理中にエラーが発生しました",
			})
		}
		return
	}

	// パスワードの検証
	if !user.CheckPassword(req.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "メールアドレスまたはパスワードが間違っています",
		})
		return
	}

	// JWTトークンの生成
	token, err := middleware.GenerateJWT(user, req.Remember)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "認証トークンの生成に失敗しました",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "ログインに成功しました",
		"user":    user.ToResponse(),
		"token":   token,
	})
}

// Logout ログアウト
func (ac *AuthController) Logout(c *gin.Context) {
	// JWTはステートレスなので、クライアント側でトークンを削除するだけ
	c.JSON(http.StatusOK, gin.H{
		"message": "ログアウトしました",
	})
}

// Me 現在のユーザー情報取得
func (ac *AuthController) Me(c *gin.Context) {
	user, exists := middleware.GetCurrentUser(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "認証が必要です",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"user": user.ToResponse(),
	})
}

// UpdateProfile プロフィール更新
func (ac *AuthController) UpdateProfile(c *gin.Context) {
	user, exists := middleware.GetCurrentUser(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "認証が必要です",
		})
		return
	}

	var req models.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "入力データが無効です",
			"details": err.Error(),
		})
		return
	}

	// メールアドレスの重複チェック（自分以外）
	var existingUser models.User
	if err := config.DB.Where("email = ? AND id != ?", req.Email, user.ID).First(&existingUser).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{
			"error": "このメールアドレスは既に使用されています",
		})
		return
	}

	// プロフィールの更新
	user.Name = req.Name
	user.Email = req.Email

	if err := config.DB.Save(user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "プロフィールの更新に失敗しました",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "プロフィールを更新しました",
		"user":    user.ToResponse(),
	})
}

// ChangePassword パスワード変更
func (ac *AuthController) ChangePassword(c *gin.Context) {
	user, exists := middleware.GetCurrentUser(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "認証が必要です",
		})
		return
	}

	var req models.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "入力データが無効です",
			"details": err.Error(),
		})
		return
	}

	// 現在のパスワードの検証
	if !user.CheckPassword(req.CurrentPassword) {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "現在のパスワードが間違っています",
		})
		return
	}

	// 新しいパスワードの設定
	if err := user.SetPassword(req.NewPassword); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "パスワードの暗号化に失敗しました",
		})
		return
	}

	// データベースの更新
	if err := config.DB.Save(user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "パスワードの更新に失敗しました",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "パスワードを変更しました",
	})
}
