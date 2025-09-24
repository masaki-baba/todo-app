#!/bin/bash

# Todo App セットアップスクリプト

echo "🚀 Todo App セットアップを開始します..."

# Node.js/npm/yarnの確認
if ! command -v node &> /dev/null; then
    echo "❌ Node.jsがインストールされていません"
    echo "https://nodejs.org/ からインストールしてください"
    exit 1
fi

if ! command -v yarn &> /dev/null; then
    echo "❌ Yarnがインストールされていません"
    echo "npm install -g yarn でインストールしてください"
    exit 1
fi

# Goの確認
if ! command -v go &> /dev/null; then
    echo "❌ Goがインストールされていません"
    echo "https://golang.org/ からインストールしてください"
    exit 1
fi

# 環境変数ファイルのコピー
if [ ! -f ".env" ]; then
    echo "📋 環境変数ファイルをコピー中..."
    cp .env.example .env
fi

if [ ! -f "backend/.env" ]; then
    echo "📋 バックエンド環境変数ファイルをコピー中..."
    cp backend/.env backend/.env.backup 2>/dev/null || true
fi

if [ ! -f "frontend/.env" ]; then
    echo "📋 フロントエンド環境変数ファイルをコピー中..."
    cp frontend/.env frontend/.env.backup 2>/dev/null || true
fi

# ルートディレクトリの依存関係インストール
echo "📦 ルート依存関係をインストール中..."
npm install

# バックエンド依存関係
echo "🔧 バックエンド依存関係をインストール中..."
cd backend
go mod tidy
cd ..

# フロントエンド依存関係
echo "🎨 フロントエンド依存関係をインストール中..."
cd frontend
yarn install
cd ..

echo ""
echo "✅ セットアップ完了！"
echo ""
echo "🚀 開発サーバーを起動するには:"
echo "   make dev"
echo "   または"
echo "   npm run dev"
echo ""
echo "📍 アクセス先:"
echo "   フロントエンド: http://localhost:5173"
echo "   バックエンド API: http://localhost:8080"
echo ""
echo "🔑 テストアカウント:"
echo "   Email: test@example.com"
echo "   Password: password123"
echo ""
