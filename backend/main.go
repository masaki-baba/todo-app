package main

import (
	"log"
	"os"
	"todoapp/config"
	"todoapp/routes"

	"github.com/joho/godotenv"
)

func main() {
	// 環境変数の読み込み
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .envファイルが見つかりません。環境変数を直接使用します。")
	}

	// データベースの初期化
	config.InitDatabase()
	defer config.CloseDatabase()

	// 初期データの投入（開発環境のみ）
	if err := config.SeedDatabase(); err != nil {
		log.Printf("Warning: 初期データの投入に失敗しました: %v", err)
	}

	// ルーティングの設定
	r := routes.SetupRoutes()

	// サーバーのポート設定
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("サーバーを起動しています... ポート: %s", port)
	log.Printf("API エンドポイント: http://localhost:%s/api", port)
	log.Printf("ヘルスチェック: http://localhost:%s/health", port)

	// サーバーの起動
	if err := r.Run(":" + port); err != nil {
		log.Fatal("サーバーの起動に失敗しました: ", err)
	}
}
