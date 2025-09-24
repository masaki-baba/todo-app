package config

import (
	"fmt"
	"log"
	"os"
	"todoapp/models"

	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

// InitDatabase データベースの初期化
func InitDatabase() {
	var err error
	
	dbDriver := os.Getenv("DB_DRIVER")
	if dbDriver == "" {
		dbDriver = "sqlite" // デフォルトはSQLite
	}

	// ログレベルの設定
	logLevel := logger.Silent
	if os.Getenv("GIN_MODE") != "release" {
		logLevel = logger.Info
	}

	config := &gorm.Config{
		Logger: logger.Default.LogMode(logLevel),
	}

	switch dbDriver {
	case "postgres":
		dsn := fmt.Sprintf(
			"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=%s",
			os.Getenv("DB_HOST"),
			os.Getenv("DB_USER"),
			os.Getenv("DB_PASSWORD"),
			os.Getenv("DB_NAME"),
			os.Getenv("DB_PORT"),
			os.Getenv("DB_SSLMODE"),
			os.Getenv("DB_TIMEZONE"),
		)
		DB, err = gorm.Open(postgres.Open(dsn), config)
	case "sqlite":
		dbSource := os.Getenv("DB_SOURCE")
		if dbSource == "" {
			dbSource = "todo.db"
		}
		DB, err = gorm.Open(sqlite.Open(dbSource), config)
	default:
		log.Fatal("サポートされていないデータベースドライバー: " + dbDriver)
	}

	if err != nil {
		log.Fatal("データベースへの接続に失敗しました: ", err)
	}

	log.Println("データベースに正常に接続しました")

	// マイグレーションの実行
	if err := runMigrations(); err != nil {
		log.Fatal("マイグレーションに失敗しました: ", err)
	}
}

// runMigrations データベースマイグレーションの実行
func runMigrations() error {
	log.Println("データベースマイグレーションを開始します...")

	// テーブルの作成・更新
	err := DB.AutoMigrate(
		&models.User{},
		&models.Task{},
	)
	if err != nil {
		return fmt.Errorf("マイグレーションエラー: %w", err)
	}

	log.Println("データベースマイグレーションが完了しました")
	return nil
}

// CloseDatabase データベース接続のクローズ
func CloseDatabase() {
	if DB != nil {
		sqlDB, err := DB.DB()
		if err != nil {
			log.Printf("データベース接続の取得に失敗しました: %v", err)
			return
		}
		
		if err := sqlDB.Close(); err != nil {
			log.Printf("データベース接続のクローズに失敗しました: %v", err)
		} else {
			log.Println("データベース接続をクローズしました")
		}
	}
}

// GetDB データベースインスタンスの取得
func GetDB() *gorm.DB {
	return DB
}

// SeedDatabase 初期データの投入（開発用）
func SeedDatabase() error {
	// 開発環境でのみ実行
	if os.Getenv("GIN_MODE") == "release" {
		return nil
	}

	log.Println("初期データの投入を開始します...")

	// 既存データがある場合はスキップ
	var userCount int64
	DB.Model(&models.User{}).Count(&userCount)
	if userCount > 0 {
		log.Println("既存データが存在するため、初期データの投入をスキップします")
		return nil
	}

	// テストユーザーの作成
	testUser := models.User{
		Name:     "テストユーザー",
		Email:    "test@example.com",
		Password: "password123", // BeforeCreateでハッシュ化される
	}

	if err := DB.Create(&testUser).Error; err != nil {
		return fmt.Errorf("テストユーザーの作成に失敗しました: %w", err)
	}

	// サンプルタスクの作成
	sampleTasks := []models.Task{
		{
			Title:       "プロジェクトの企画書作成",
			Description: "新しいプロジェクトの企画書を作成する",
			Priority:    "high",
			UserID:      testUser.ID,
		},
		{
			Title:       "会議の準備",
			Description: "来週の会議資料を準備する",
			Priority:    "medium",
			UserID:      testUser.ID,
		},
		{
			Title:       "メールの返信",
			Description: "溜まっているメールに返信する",
			Priority:    "low",
			IsCompleted: 1,
			UserID:      testUser.ID,
		},
	}

	for _, task := range sampleTasks {
		if err := DB.Create(&task).Error; err != nil {
			return fmt.Errorf("サンプルタスクの作成に失敗しました: %w", err)
		}
	}

	log.Println("初期データの投入が完了しました")
	return nil
}
