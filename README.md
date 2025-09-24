# ToDoApp - Vue.js + Go フルスタックアプリケーション

モダンなタスク管理アプリケーション。Vue 3 + Pug + SCSS のフロントエンドと Go + Gin + GORM のバックエンドで構築されています。

## 📋 機能

### ✨ 主要機能
- **ユーザー認証**: JWT認証によるログイン・新規登録
- **タスク管理**: CRUD操作（作成・読み取り・更新・削除）
- **サブタスク**: 階層構造のタスク管理
- **フィルタリング**: ステータス・優先度・期限日による絞り込み
- **検索機能**: タイトル・説明での全文検索
- **ソート機能**: 作成日・期限日・優先度・タイトルでのソート
- **ページネーション**: 大量データの効率的な表示
- **レスポンシブデザイン**: モバイル・タブレット・デスクトップ対応

### 🎨 UI/UX機能
- **リスト・グリッド表示**: 表示形式の切り替え
- **モーダルダイアログ**: タスク詳細・編集フォーム
- **リアルタイム更新**: 状態変更の即座な反映
- **エラーハンドリング**: 分かりやすいエラーメッセージ
- **ローディング状態**: 処理中の視覚的フィードバック

## 🏗️ 技術スタック

### フロントエンド
- **Vue 3** - Composition API
- **Pug** - HTMLテンプレートエンジン
- **SCSS** - CSSプリプロセッサ
- **Vue Router** - SPA ルーティング
- **Pinia** - 状態管理
- **Axios** - HTTP クライアント
- **Vite** - ビルドツール

### バックエンド
- **Go 1.25** - プログラミング言語
- **Gin** - Web フレームワーク
- **GORM** - ORM ライブラリ
- **JWT** - 認証トークン
- **SQLite** - 開発用データベース
- **PostgreSQL** - 本番用データベース（対応済み）

## 📁 プロジェクト構造

```
toDoApp/
├── frontend/                 # Vue.js フロントエンド
│   ├── src/
│   │   ├── components/       # Vue コンポーネント
│   │   │   ├── common/       # 共通コンポーネント
│   │   │   ├── layout/       # レイアウトコンポーネント
│   │   │   └── task/         # タスク関連コンポーネント
│   │   ├── views/            # ページコンポーネント
│   │   ├── stores/           # Pinia ストア
│   │   ├── services/         # API サービス
│   │   ├── assets/styles/    # SCSS スタイル
│   │   └── utils/            # ユーティリティ関数
│   ├── public/               # 静的ファイル
│   └── package.json          # 依存関係
├── backend/                  # Go バックエンド
│   ├── models/               # データモデル
│   ├── controllers/          # API コントローラー
│   ├── middleware/           # ミドルウェア
│   ├── routes/               # ルーティング
│   ├── config/               # 設定・DB接続
│   ├── .env                  # 環境変数
│   └── main.go               # エントリーポイント
└── design.md                 # 技術仕様書
```

## 🚀 セットアップ・起動方法

### 前提条件
- **Node.js** 18+ および **Yarn**
- **Go** 1.25+

### 1. リポジトリのクローン
```bash
git clone <repository-url>
cd toDoApp
```

### 2. クイックスタート（推奨）

```bash
# 自動セットアップスクリプトを実行
./scripts/setup.sh

# 開発サーバーを起動（フロントエンド + バックエンド同時起動）
make dev
# または
npm run dev
```

### 3. 手動セットアップ

```bash
# 依存関係の一括インストール
npm run install
# または
make install

# 環境変数ファイルをコピー
cp .env.example .env

# 開発サーバーを起動
make dev
# または
npm run dev
```

### 4. 個別起動

```bash
# バックエンドのみ起動
make dev-backend

# フロントエンドのみ起動  
make dev-frontend
```

サーバーが起動すると以下のURLでアクセス可能です：
- **フロントエンド**: `http://localhost:5173`
- **バックエンド API**: `http://localhost:8080`

## 📋 利用可能なコマンド

| コマンド | 説明 |
|---------|------|
| `make dev` または `npm run dev` | フロントエンド + バックエンドを同時起動 |
| `make install` または `npm run install` | 依存関係の一括インストール |
| `make build` | プロダクションビルド |
| `make clean` | ビルドファイルとキャッシュの削除 |
| `make setup` | 初回セットアップ（install + dev） |
| `make dev-frontend` | フロントエンドのみ起動 |
| `make dev-backend` | バックエンドのみ起動 |
| `./scripts/setup.sh` | 自動セットアップスクリプト |

## 🔧 環境設定

### バックエンド環境変数 (.env)

```env
# データベース設定
DB_DRIVER=sqlite
DB_SOURCE=todo.db

# JWT設定
JWT_SECRET=your-secret-key-change-this-in-production
JWT_EXPIRATION=24h

# サーバー設定
PORT=8080
GIN_MODE=debug

# CORS設定
ALLOWED_ORIGINS=http://localhost:5173
```

### フロントエンド環境変数 (.env)

```env
VITE_API_BASE_URL=http://localhost:8080/api
```

## 📡 API エンドポイント

### 認証関連
- `POST /api/auth/register` - ユーザー登録
- `POST /api/auth/login` - ログイン
- `POST /api/auth/logout` - ログアウト

### ユーザー関連（認証必要）
- `GET /api/user/me` - 現在のユーザー情報取得
- `PUT /api/user/profile` - プロフィール更新
- `PUT /api/user/password` - パスワード変更

### タスク関連（認証必要）
- `GET /api/tasks` - タスク一覧取得（フィルタリング・ページネーション対応）
- `POST /api/tasks` - タスク作成
- `GET /api/tasks/stats` - タスク統計取得
- `GET /api/tasks/:id` - タスク詳細取得
- `PUT /api/tasks/:id` - タスク更新
- `PATCH /api/tasks/:id/toggle` - タスク完了状態切り替え
- `DELETE /api/tasks/:id` - タスク削除

### ヘルスチェック
- `GET /health` - サーバー状態確認

## 🧪 テスト用データ

初回起動時に以下のテストデータが自動的に作成されます：

**テストユーザー**
- メールアドレス: `test@example.com`
- パスワード: `password123`

**サンプルタスク**
- プロジェクトの企画書作成（高優先度）
- 会議の準備（中優先度）
- メールの返信（低優先度・完了済み）

## 🔨 開発コマンド

### フロントエンド
```bash
yarn dev          # 開発サーバー起動
yarn build        # 本番ビルド
yarn preview      # ビルド結果のプレビュー
yarn lint         # コードリンティング
```

### バックエンド
```bash
go run main.go    # 開発サーバー起動
go build          # バイナリビルド
go test ./...     # テスト実行
go mod tidy       # 依存関係の整理
```

## 🚀 本番デプロイ

### フロントエンド（Netlify / Vercel）
```bash
cd frontend
yarn build
# dist/ フォルダをデプロイ
```

### バックエンド（Heroku / Railway）
```bash
cd backend
# 環境変数を本番用に設定
# PostgreSQL データベースの設定
go build -o main .
```

## 🛠️ カスタマイズ

### スタイルのカスタマイズ
- `frontend/src/assets/styles/_variables.scss` - カラー・フォント・スペーシング
- `frontend/src/assets/styles/components/` - コンポーネント固有のスタイル

### API の拡張
- `backend/models/` - データモデルの追加・変更
- `backend/controllers/` - API エンドポイントの追加
- `backend/routes/routes.go` - ルーティングの設定

## 📝 ライセンス

このプロジェクトは MIT ライセンスの下で公開されています。

## 🤝 コントリビューション

1. フォークしてください
2. フィーチャーブランチを作成してください (`git checkout -b feature/amazing-feature`)
3. 変更をコミットしてください (`git commit -m 'Add some amazing feature'`)
4. ブランチにプッシュしてください (`git push origin feature/amazing-feature`)
5. プルリクエストを開いてください

## 📞 サポート

問題や質問がある場合は、GitHub Issues でお気軽にお知らせください。
