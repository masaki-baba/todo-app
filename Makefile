# Makefile for Todo App

.PHONY: help install dev build clean setup test

# デフォルトターゲット
help:
	@echo "利用可能なコマンド:"
	@echo "  make setup     - 初回セットアップ（依存関係インストール + 開発サーバー起動）"
	@echo "  make install   - 依存関係のインストール"
	@echo "  make dev       - 開発サーバーの起動（フロントエンド + バックエンド）"
	@echo "  make build     - プロダクションビルド"
	@echo "  make test      - テストの実行"
	@echo "  make clean     - ビルドファイルとキャッシュの削除"

# 初回セットアップ
setup: install dev

# 依存関係のインストール
install:
	@echo "📦 依存関係をインストール中..."
	@echo "🔧 バックエンド依存関係..."
	cd backend && go mod tidy
	@echo "🔧 フロントエンド依存関係..."
	cd frontend && yarn install
	@echo "✅ 依存関係のインストール完了"

# 開発サーバー起動
dev:
	@echo "🚀 開発サーバーを起動中..."
	@echo "📍 バックエンド: http://localhost:8080"
	@echo "📍 フロントエンド: http://localhost:5173"
	@echo "🔑 テストアカウント: test@example.com / password123"
	npm run dev

# プロダクションビルド
build:
	@echo "🏗️  プロダクションビルド中..."
	cd frontend && yarn build
	cd backend && go build -o todoapp main.go
	@echo "✅ ビルド完了"

# テスト実行
test:
	@echo "🧪 テスト実行中..."
	cd frontend && yarn test

# クリーンアップ
clean:
	@echo "🧹 クリーンアップ中..."
	rm -rf frontend/dist
	rm -rf frontend/node_modules
	rm -f backend/todoapp
	rm -f backend/todo.db
	@echo "✅ クリーンアップ完了"

# バックエンドのみ起動
dev-backend:
	@echo "🔧 バックエンドサーバーを起動中..."
	cd backend && go run main.go

# フロントエンドのみ起動
dev-frontend:
	@echo "🎨 フロントエンドサーバーを起動中..."
	cd frontend && yarn dev
