# Employee API

Go + Gin + PostgreSQL を使用した社員管理APIです。本番環境では ALB→Lambda、開発環境では Docker で動作します。

## 特徴

- **クリーンアーキテクチャ**: Domain-Driven Design に基づいた層分離
- **依存性注入**: uber-go/fx による型安全な DI
- **フィールドマスキング**: セキュリティ要件に応じた情報隠蔽
- **環境分岐**: サーバーモードと Lambda モードの切り替え
- **ホットリロード**: air による開発効率向上

## 技術スタック

- **言語**: Go 1.24
- **フレームワーク**: Gin
- **データベース**: PostgreSQL 14
- **ORM**: pgx/v5 (Pure Go PostgreSQL driver)
- **DI**: uber-go/fx
- **コンテナ**: Docker + docker-compose
- **AWS**: Lambda + ALB

## ディレクトリ構成

```
employee_api/
├─ go.mod, go.sum          # 依存関係管理
├─ Makefile               # ビルド・実行用コマンド
├─ Dockerfile             # コンテナイメージ定義
├─ docker-compose.yml     # 開発環境構成
├─ .air.toml             # ホットリロード設定
├─ .env.local            # 環境変数
├─ db/migrations/        # データベースマイグレーション
└─ src/
   ├─ main.go            # アプリケーションエントリーポイント
   ├─ config/            # 設定管理
   ├─ domain/            # ドメインエンティティとリポジトリインターフェース
   ├─ usecase/           # ビジネスロジック層
   ├─ interface/web/     # プレゼンテーション層（コントローラー・ミドルウェア）
   ├─ infrastructure/    # インフラ層（DB・ログ・HTTP）
   └─ runtime/           # 依存性注入・起動処理
```

## クイックスタート

### 1. 開発環境セットアップ

```bash
# リポジトリをクローン
git clone <repository-url>
cd lambda_alb

# 開発環境起動（PostgreSQL + アプリケーション）
make dev
```

### 2. データベースマイグレーション

```bash
# マイグレーション実行
docker exec -i lambda_alb-db-1 psql -U postgres -d app < db/migrations/0001_init.sql
```

### 3. API動作確認

```bash
# ヘルスチェック
curl http://localhost:8080/api/v1/health

# 社員作成
curl -X POST http://localhost:8080/api/v1/employees \
  -H "Content-Type: application/json" \
  -d '{
    "company_id": "company123",
    "name": "田中太郎",
    "email": "tanaka@example.com",
    "phone": "090-1234-5678"
  }'

# 社員取得
curl http://localhost:8080/api/v1/employees/{id}

# マスキング機能
curl "http://localhost:8080/api/v1/employees/{id}?mask=email,phone"
```

## API仕様

### エンドポイント一覧

| メソッド | パス | 説明 |
|---------|------|------|
| GET | `/api/v1/health` | ヘルスチェック |
| POST | `/api/v1/employees` | 社員作成 |
| GET | `/api/v1/employees` | 社員検索 |
| GET | `/api/v1/employees/:id` | 社員取得 |
| PUT | `/api/v1/employees/:id` | 社員更新 |
| DELETE | `/api/v1/employees/:id` | 社員削除 |

### 社員作成 (POST /api/v1/employees)

```json
{
  "company_id": "company123",
  "name": "田中太郎",
  "email": "tanaka@example.com",
  "phone": "090-1234-5678"
}
```

### 社員検索 (GET /api/v1/employees)

**クエリパラメータ:**
- `company_id`: 会社ID でフィルタ
- `name_like`: 名前の部分一致検索
- `limit`: 取得件数制限 (デフォルト: 20)
- `offset`: オフセット (デフォルト: 0)
- `mask`: マスキング対象フィールド (例: `email,phone`)

**例:**
```bash
# 会社IDでフィルタ
curl "http://localhost:8080/api/v1/employees?company_id=company123"

# 名前で検索
curl "http://localhost:8080/api/v1/employees?name_like=田中"

# ページネーション
curl "http://localhost:8080/api/v1/employees?limit=10&offset=20"

# マスキング付き検索
curl "http://localhost:8080/api/v1/employees?mask=email,phone"
```

### レスポンス形式

**単一取得:**
```json
{
  "id": "09ab1cd6-d620-4221-a3bf-aa6016998a70",
  "company_id": "company123",
  "name": "田中太郎",
  "email": "tanaka@example.com",
  "phone": "090-1234-5678"
}
```

**検索結果:**
```json
{
  "items": [
    {
      "id": "09ab1cd6-d620-4221-a3bf-aa6016998a70",
      "company_id": "company123",
      "name": "田中太郎",
      "email": "tanaka@example.com",
      "phone": "090-1234-5678"
    }
  ],
  "total": 1
}
```

**マスキング適用時:**
```json
{
  "id": "09ab1cd6-d620-4221-a3bf-aa6016998a70",
  "company_id": "company123",
  "name": "田中太郎",
  "email": "***masked***",
  "phone": "***masked***"
}
```

## 開発用コマンド

```bash
# DB のみ起動
make up

# 開発環境起動（DB + アプリケーション）
make dev

# ログ確認
make logs

# 環境停止
make down

# 本番用ビルド
make build

# Lambda 用 ZIP 作成
make lambda-zip

# テスト実行
make test

# クリーンアップ
make clean
```

## 環境変数

**開発環境 (.env.local):**
```env
APP_MODE=server
HTTP_ADDR=:8080

DB_HOST=db
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=app
DB_SSLMODE=disable
```

**本番環境 (Lambda):**
```env
APP_MODE=lambda

DB_HOST=your-rds-endpoint
DB_PORT=5432
DB_USER=your-username
DB_PASSWORD=your-password
DB_NAME=your-database
DB_SSLMODE=require
```

## AWS Lambda デプロイ

### 1. Lambda 用ビルド
```bash
make lambda-zip
# bin/app.zip が生成される
```

### 2. Lambda 関数作成
- Runtime: `provided.al2`
- Handler: `app`
- Environment variables: 上記本番環境変数を設定

### 3. ALB 設定
- Target Group: Lambda を指定
- Health Check: `/api/v1/health`

## データベーススキーマ

```sql
CREATE TABLE employees (
  id TEXT PRIMARY KEY,
  company_id TEXT NOT NULL,
  name TEXT NOT NULL,
  email CITEXT NOT NULL,
  phone TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL,
  updated_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX idx_employees_company ON employees(company_id);
CREATE INDEX idx_employees_name_gin ON employees USING GIN (to_tsvector('simple', name));
```

## アーキテクチャ

```
┌─────────────────┐    ┌─────────────────┐
│   Presentation  │    │   Infrastructure│
│   (Gin Router)  │    │   (PostgreSQL)  │
└─────────┬───────┘    └─────────┬───────┘
          │                      │
┌─────────▼───────┐    ┌─────────▼───────┐
│    Use Case     │    │   Repository    │
│  (Business      │◄──►│ (Data Access)   │
│   Logic)        │    │                 │
└─────────┬───────┘    └─────────▲───────┘
          │                      │
┌─────────▼──────────────────────┴───────┐
│             Domain                     │
│        (Entities & Interfaces)         │
└────────────────────────────────────────┘
```

## セキュリティ

- **フィールドマスキング**: 機密情報の動的隠蔽
- **入力検証**: 必須フィールドのバリデーション
- **SQL インジェクション対策**: パラメータ化クエリ使用
- **ログ出力**: リクエスト・レスポンス情報の構造化ログ

## トラブルシューティング

### よくある問題

**1. コンテナが起動しない**
```bash
# ログを確認
make logs

# コンテナを再起動
make down && make dev
```

**2. DB 接続エラー**
```bash
# DB の状態確認
docker ps
docker exec lambda_alb-db-1 pg_isready -U postgres
```

**3. 依存関係エラー**
```bash
# Go モジュールを更新
go mod tidy
```

## ライセンス

MIT License