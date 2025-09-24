package middleware

import (
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"todoapp/config"
	"todoapp/models"
)

// JWTClaims JWT用のカスタムクレーム
type JWTClaims struct {
	UserID uint   `json:"user_id"`
	Email  string `json:"email"`
	jwt.RegisteredClaims
}

// AuthMiddleware 認証ミドルウェア
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Authorizationヘッダーからトークンを取得
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "認証トークンが必要です",
			})
			c.Abort()
			return
		}

		// "Bearer "プレフィックスを確認・除去
		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == authHeader {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "無効な認証形式です",
			})
			c.Abort()
			return
		}

		// トークンの検証
		token, err := jwt.ParseWithClaims(tokenString, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
			return []byte(os.Getenv("JWT_SECRET")), nil
		})

		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "無効な認証トークンです",
			})
			c.Abort()
			return
		}

		// クレームの取得
		claims, ok := token.Claims.(*JWTClaims)
		if !ok || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "無効な認証トークンです",
			})
			c.Abort()
			return
		}

		// ユーザーの存在確認
		var user models.User
		if err := config.DB.First(&user, claims.UserID).Error; err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "ユーザーが見つかりません",
			})
			c.Abort()
			return
		}

		// コンテキストにユーザー情報を設定
		c.Set("user", user)
		c.Set("user_id", user.ID)

		c.Next()
	}
}

// GenerateJWT JWTトークンの生成
func GenerateJWT(user models.User, remember bool) (string, error) {
	// トークンの有効期限を設定
	var expirationTime time.Time
	if remember {
		// "ログイン状態を保持"の場合は30日
		expirationTime = time.Now().Add(30 * 24 * time.Hour)
	} else {
		// 通常は24時間
		expirationTime = time.Now().Add(24 * time.Hour)
	}

	// クレームの作成
	claims := &JWTClaims{
		UserID: user.ID,
		Email:  user.Email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    "todoapp",
			Subject:   "user_auth",
		},
	}

	// トークンの作成
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// トークンの署名
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "default-secret-key" // 開発用デフォルト
	}

	tokenString, err := token.SignedString([]byte(jwtSecret))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

// GetCurrentUser コンテキストから現在のユーザーを取得
func GetCurrentUser(c *gin.Context) (*models.User, bool) {
	user, exists := c.Get("user")
	if !exists {
		return nil, false
	}

	currentUser, ok := user.(models.User)
	if !ok {
		return nil, false
	}

	return &currentUser, true
}

// GetCurrentUserID コンテキストから現在のユーザーIDを取得
func GetCurrentUserID(c *gin.Context) (uint, bool) {
	userID, exists := c.Get("user_id")
	if !exists {
		return 0, false
	}

	currentUserID, ok := userID.(uint)
	if !ok {
		return 0, false
	}

	return currentUserID, true
}
