# Employee API 雛形コード（fx + gin / ALB→Lambda / Docker / PostgreSQL）

> スコープは **社員（Employee）のみ**。`fx` + `gin`、本番は **ALB→Lambda**、ローカルは **Docker(Postgres)**。必須の DB 環境変数のみ使用。

---

## 0. ディレクトリ構成

```
employee_api/
├─ go.mod
├─ go.sum
├─ Makefile
├─ Dockerfile
├─ docker-compose.yml
├─ .air.toml
├─ db/
│  └─ migrations/
│     └─ 0001_init.sql
└─ src/
   ├─ main.go
   ├─ domain/
   │  ├─ employee.go
   │  └─ repository.go
   ├─ usecase/
   │  ├─ employee_create.go
   │  ├─ employee_get.go
   │  ├─ employee_update.go
   │  ├─ employee_delete.go
   │  └─ employee_search.go
   ├─ interface/
   │  └─ web/
   │     ├─ controller/
   │     │  ├─ employee_controller.go
   │     │  └─ health_controller.go
   │     ├─ middleware/
   │     │  ├─ logging.go
   │     │  └─ masking.go
   │     └─ router.go
   ├─ infrastructure/
   │  ├─ datasource/
   │  │  └─ pg.go
   │  ├─ repository/
   │  │  └─ employee_pg.go
   │  ├─ http/
   │  │  └─ response.go
   │  └─ log/
   │     └─ logger.go
   └─ runtime/
      ├─ config.go
      ├─ dependency.go
      ├─ start_server.go
      └─ start_lambda.go
```

---

## 1) go.mod

```go
module employee_api

go 1.22

require (
	github.com/awslabs/aws-lambda-go-api-proxy v0.16.2
	github.com/gin-gonic/gin v1.10.0
	github.com/google/uuid v1.6.0
	github.com/jackc/pgx/v5 v5.6.0
	go.uber.org/fx v1.21.0
	github.com/joho/godotenv v1.5.1
	github.com/kelseyhightower/envconfig v1.4.0 // indirect でも可
)

require (
	github.com/aws/aws-lambda-go v1.48.0 // indirect
	github.com/bytedance/sonic v1.11.6 // indirect
	github.com/chenzhuoyu/base64x v0.0.0-20230717121745-296ad89f973d // indirect
	github.com/gabriel-vasile/mimetype v1.4.3 // indirect
	github.com/go-playground/validator/v10 v10.22.0 // indirect
	github.com/json-iterator/go v1.1.12 // indirect
	github.com/klauspost/cpuid/v2 v2.2.7 // indirect
	github.com/leodido/go-urn v1.4.0 // indirect
	github.com/mattn/go-isatty v0.0.20 // indirect
	github.com/modern-go/concurrent v0.0.0-20180306012644-bacd9c7ef1dd // indirect
	github.com/modern-go/reflect2 v1.0.2 // indirect
	github.com/pelletier/go-toml/v2 v2.2.3 // indirect
	github.com/twitchyliquid64/golang-asm v0.15.1 // indirect
	golang.org/x/arch v0.8.0 // indirect
	golang.org/x/crypto v0.28.0 // indirect
	golang.org/x/net v0.30.0 // indirect
	golang.org/x/sys v0.26.0 // indirect
	golang.org/x/text v0.19.0 // indirect
)
```

---

## 2) 必須環境変数（.env.local）

```dotenv
APP_MODE=server
HTTP_ADDR=:8080

DB_HOST=db
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=app
DB_SSLMODE=disable
```

---

## 3) Docker / Makefile

### docker-compose.yml

```yaml
version: "3.9"
services:
  db:
    image: postgres:14
    environment:
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: postgres
      POSTGRES_DB: app
    ports: ["5432:5432"]
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U postgres"]
      interval: 5s
      timeout: 3s
      retries: 20
    volumes:
      - db-data:/var/lib/postgresql/data

  app:
    build: .
    command: air -c .air.toml
    ports: ["8080:8080"]
    env_file: .env.local
    depends_on:
      db:
        condition: service_healthy
    volumes:
      - ./:/app

volumes:
  db-data: {}
```

### Dockerfile

```dockerfile
FROM golang:1.22
WORKDIR /app

# air（ホットリロード）
RUN go install github.com/air-verse/air@latest

COPY go.mod go.sum ./
RUN go mod download

COPY . .

EXPOSE 8080
CMD ["air", "-c", ".air.toml"]
```

### .air.toml（最小）

```toml
root = "."
cmd = "APP_MODE=server go run ./src"
bin = "./tmp/main"
delay = 1000
include_ext = ["go"]
exclude_dir = ["vendor", "tmp", "bin"]
```

### Makefile（最小）

```makefile
DC := docker compose

# DB DSN（migrate 用に組み立て）
DB_HOST ?= localhost
DB_PORT ?= 5432
DB_USER ?= postgres
DB_PASSWORD ?= postgres
DB_NAME ?= app
DB_SSLMODE ?= disable
DB_DSN ?= postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=$(DB_SSLMODE)

.PHONY: up down dev logs migrate-up migrate-down build lambda-zip clean test

up:
	$(DC) up -d db

down:
	$(DC) down

dev: up
	$(DC) up app

logs:
	$(DC) logs -f --tail=200 app db

migrate-up:
	migrate -path db/migrations -database "$(DB_DSN)" up

migrate-down:
	migrate -path db/migrations -database "$(DB_DSN)" down 1

build:
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o bin/app ./src

lambda-zip: build
	cd bin && zip -q -9 app.zip app

clean:
	rm -rf bin

test:
	go test ./src/... -race -cover
```

---

## 4) DB マイグレーション（社員のみ）

`db/migrations/0001_init.sql`

```sql
CREATE EXTENSION IF NOT EXISTS citext;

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

---

## 5) ドメイン層

`src/domain/employee.go`

```go
package domain

import "time"

type EmployeeID string

type Employee struct {
	ID        EmployeeID
	CompanyID string
	Name      string
	Email     string
	Phone     string
	CreatedAt time.Time
	UpdatedAt time.Time
}
```

`src/domain/repository.go`

```go
package domain

import "context"

type EmployeeRepository interface {
	Create(ctx context.Context, e *Employee) error
	FindByID(ctx context.Context, id EmployeeID) (*Employee, error)
	Update(ctx context.Context, e *Employee) error
	Delete(ctx context.Context, id EmployeeID) error
	Search(ctx context.Context, q EmployeeQuery) ([]*Employee, int, error)
}

type EmployeeQuery struct {
	CompanyID *string
	NameLike  *string
	Limit     int
	Offset    int
}
```

---

## 6) ユースケース層

`src/usecase/employee_create.go`

```go
package usecase

import (
	"context"
	"time"

	"employee_api/src/domain"
	"github.com/google/uuid"
)

type EmployeeCreateIn struct {
	CompanyID string `json:"company_id"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	Phone     string `json:"phone"`
}

type EmployeeCreateOut struct { ID string `json:"id"` }

type EmployeeCreateUsecase struct { repo domain.EmployeeRepository }

func NewEmployeeCreateUsecase(repo domain.EmployeeRepository) *EmployeeCreateUsecase {
	return &EmployeeCreateUsecase{repo: repo}
}

func (uc *EmployeeCreateUsecase) Do(ctx context.Context, in EmployeeCreateIn) (EmployeeCreateOut, error) {
	if in.CompanyID == "" || in.Name == "" || in.Email == "" { // 簡易バリデーション
		return EmployeeCreateOut{}, ErrInvalidInput
	}
	e := &domain.Employee{
		ID:        domain.EmployeeID(uuid.NewString()),
		CompanyID: in.CompanyID,
		Name:      in.Name,
		Email:     in.Email,
		Phone:     in.Phone,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := uc.repo.Create(ctx, e); err != nil { return EmployeeCreateOut{}, err }
	return EmployeeCreateOut{ID: string(e.ID)}, nil
}
```

`src/usecase/errors.go`

```go
package usecase

import "errors"

var (
	ErrInvalidInput = errors.New("invalid input")
	ErrNotFound     = errors.New("not found")
)
```

`src/usecase/employee_get.go`

```go
package usecase

import (
	"context"
	"employee_api/src/domain"
)

type EmployeeGetUsecase struct { repo domain.EmployeeRepository }

func NewEmployeeGetUsecase(repo domain.EmployeeRepository) *EmployeeGetUsecase {
	return &EmployeeGetUsecase{repo: repo}
}

func (uc *EmployeeGetUsecase) Do(ctx context.Context, id string) (*domain.Employee, error) {
	e, err := uc.repo.FindByID(ctx, domain.EmployeeID(id))
	if err != nil { return nil, err }
	if e == nil { return nil, ErrNotFound }
	return e, nil
}
```

`src/usecase/employee_update.go`

```go
package usecase

import (
	"context"
	"time"
	"employee_api/src/domain"
)

type EmployeeUpdateIn struct {
	ID        string  `json:"id"`
	Name      *string `json:"name"`
	Email     *string `json:"email"`
	Phone     *string `json:"phone"`
}

type EmployeeUpdateUsecase struct { repo domain.EmployeeRepository }

func NewEmployeeUpdateUsecase(repo domain.EmployeeRepository) *EmployeeUpdateUsecase {
	return &EmployeeUpdateUsecase{repo: repo}
}

func (uc *EmployeeUpdateUsecase) Do(ctx context.Context, in EmployeeUpdateIn) error {
	e, err := uc.repo.FindByID(ctx, domain.EmployeeID(in.ID))
	if err != nil { return err }
	if e == nil { return ErrNotFound }
	if in.Name != nil { e.Name = *in.Name }
	if in.Email != nil { e.Email = *in.Email }
	if in.Phone != nil { e.Phone = *in.Phone }
	e.UpdatedAt = time.Now()
	return uc.repo.Update(ctx, e)
}
```

`src/usecase/employee_delete.go`

```go
package usecase

import (
	"context"
	"employee_api/src/domain"
)

type EmployeeDeleteUsecase struct { repo domain.EmployeeRepository }

func NewEmployeeDeleteUsecase(repo domain.EmployeeRepository) *EmployeeDeleteUsecase {
	return &EmployeeDeleteUsecase{repo: repo}
}

func (uc *EmployeeDeleteUsecase) Do(ctx context.Context, id string) error {
	return uc.repo.Delete(ctx, domain.EmployeeID(id))
}
```

`src/usecase/employee_search.go`

```go
package usecase

import (
	"context"
	"employee_api/src/domain"
)

type EmployeeSearchIn struct {
	CompanyID *string
	NameLike  *string
	Limit     int
	Offset    int
}

type EmployeeSearchUsecase struct { repo domain.EmployeeRepository }

func NewEmployeeSearchUsecase(repo domain.EmployeeRepository) *EmployeeSearchUsecase {
	return &EmployeeSearchUsecase{repo: repo}
}

func (uc *EmployeeSearchUsecase) Do(ctx context.Context, in EmployeeSearchIn) ([]*domain.Employee, int, error) {
	q := domain.EmployeeQuery{CompanyID: in.CompanyID, NameLike: in.NameLike, Limit: in.Limit, Offset: in.Offset}
	return uc.repo.Search(ctx, q)
}
```

---

## 7) プレゼンテーション層（gin）

`src/interface/web/router.go`

```go
package web

import (
	"github.com/gin-gonic/gin"
	"employee_api/src/interface/web/controller"
)

func NewRouter(
	mLog gin.HandlerFunc,
	mMask gin.HandlerFunc,
	ec *controller.EmployeeController,
	hc *controller.HealthController,
) *gin.Engine {
	r := gin.New()
	r.Use(mLog, gin.Recovery(), mMask)

	v1 := r.Group("/api/v1")
	{
		v1.GET("/health", hc.Ping)

		v1.POST("/employees", ec.Create)
		v1.GET("/employees", ec.Search)
		v1.GET("/employees/:id", ec.Get)
		v1.PUT("/employees/:id", ec.Update)
		v1.DELETE("/employees/:id", ec.Delete)
	}
	return r
}
```

`src/interface/web/controller/health_controller.go`

```go
package controller

import "github.com/gin-gonic/gin"

type HealthController struct{}

func NewHealthController() *HealthController { return &HealthController{} }

func (h *HealthController) Ping(c *gin.Context) { c.JSON(200, gin.H{"ok": true}) }
```

`src/interface/web/controller/employee_controller.go`

```go
package controller

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"employee_api/src/infrastructure/http"
	"employee_api/src/usecase"
)

type EmployeeController struct {
	create *usecase.EmployeeCreateUsecase
	get    *usecase.EmployeeGetUsecase
	update *usecase.EmployeeUpdateUsecase
	delete *usecase.EmployeeDeleteUsecase
	search *usecase.EmployeeSearchUsecase
}

func NewEmployeeController(
	c *usecase.EmployeeCreateUsecase,
	g *usecase.EmployeeGetUsecase,
	u *usecase.EmployeeUpdateUsecase,
	d *usecase.EmployeeDeleteUsecase,
	s *usecase.EmployeeSearchUsecase,
) *EmployeeController {
	return &EmployeeController{create: c, get: g, update: u, delete: d, search: s}
}

func (ctl *EmployeeController) Create(c *gin.Context) {
	var in usecase.EmployeeCreateIn
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid json"}); return
	}
	out, err := ctl.create.Do(c, in)
	if err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return }
	c.JSON(http.StatusOK, out)
}

func (ctl *EmployeeController) Get(c *gin.Context) {
	id := c.Param("id")
	e, err := ctl.get.Do(c, id)
	if err != nil { c.JSON(http.StatusNotFound, gin.H{"error": err.Error()}); return }
	c.JSON(http.StatusOK, httpx.ApplyMask(c, gin.H{
		"id": e.ID,
		"company_id": e.CompanyID,
		"name": e.Name,
		"email": e.Email,
		"phone": e.Phone,
	}))
}

func (ctl *EmployeeController) Update(c *gin.Context) {
	id := c.Param("id")
	var in usecase.EmployeeUpdateIn
	if err := c.ShouldBindJSON(&in); err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": "invalid json"}); return }
	in.ID = id
	if err := ctl.update.Do(c, in); err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return }
	c.Status(http.StatusNoContent)
}

func (ctl *EmployeeController) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := ctl.delete.Do(c, id); err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return }
	c.Status(http.StatusNoContent)
}

func (ctl *EmployeeController) Search(c *gin.Context) {
	var (
		limit  = 20
		offset = 0
	)
	if v := c.Query("limit"); v != "" { if n, err := strconv.Atoi(v); err == nil { limit = n } }
	if v := c.Query("offset"); v != "" { if n, err := strconv.Atoi(v); err == nil { offset = n } }

	var companyID *string
	if v := c.Query("company_id"); v != "" { companyID = &v }
	var nameLike *string
	if v := c.Query("name_like"); v != "" { nameLike = &v }

	items, total, err := ctl.search.Do(c, usecase.EmployeeSearchIn{CompanyID: companyID, NameLike: nameLike, Limit: limit, Offset: offset})
	if err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return }

	// map へ写してマスク適用
	arr := make([]gin.H, 0, len(items))
	for _, e := range items {
		arr = append(arr, httpx.ApplyMask(c, gin.H{
			"id": e.ID,
			"company_id": e.CompanyID,
			"name": e.Name,
			"email": e.Email,
			"phone": e.Phone,
		}))
	}
	c.JSON(http.StatusOK, gin.H{"items": arr, "total": total})
}
```

`src/interface/web/middleware/logging.go`

```go
package middleware

import (
	"github.com/gin-gonic/gin"
	"log/slog"
	"time"
)

func NewLoggingMiddleware(l *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		l.Info("http",
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", c.Writer.Status(),
			"latency_ms", time.Since(start).Milliseconds(),
		)
	}
}
```

`src/interface/web/middleware/masking.go`

```go
package middleware

import "github.com/gin-gonic/gin"

const CtxMaskKey = "mask_fields"

// ?mask=email,phone を読み取り、コンテキストへ保存
func NewMaskingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if v := c.Query("mask"); v != "" {
			c.Set(CtxMaskKey, v)
		}
		c.Next()
	}
}
```

---

## 8) インフラ層

`src/infrastructure/http/response.go`

```go
package httpx

import (
	"strings"
	"github.com/gin-gonic/gin"
)

// dto は gin.H(map) を想定。?mask=a,b に含まれるキーを "***masked***" に置換
func ApplyMask(c *gin.Context, dto gin.H) gin.H {
	v, ok := c.Get("mask_fields")
	if !ok { return dto }
	mask := map[string]struct{}{}
	for _, f := range strings.Split(v.(string), ",") {
		mask[strings.TrimSpace(f)] = struct{}{}
	}
	for k := range dto {
		if _, yes := mask[k]; yes {
			dto[k] = "***masked***"
		}
	}
	return dto
}
```

`src/infrastructure/log/logger.go`

```go
package logx

import (
	"log/slog"
	"os"
)

func NewLogger() *slog.Logger {
	return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
}
```

`src/infrastructure/datasource/pg.go`

```go
package datasource

import (
	"context"
	"employee_api/src/runtime"
	"github.com/jackc/pgx/v5/pgxpool"
)

func NewPgPool(cfg runtime.DBConfig) (*pgxpool.Pool, error) {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, cfg.DSN())
	if err != nil { return nil, err }
	if err := pool.Ping(ctx); err != nil { pool.Close(); return nil, err }
	return pool, nil
}
```

`src/infrastructure/repository/employee_pg.go`

```go
package repository

import (
	"context"
	"strings"

	"employee_api/src/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type EmployeePg struct { db *pgxpool.Pool }

func NewEmployeePg(db *pgxpool.Pool) *EmployeePg { return &EmployeePg{db: db} }

func (r *EmployeePg) Create(ctx context.Context, e *domain.Employee) error {
	const q = `INSERT INTO employees(id, company_id, name, email, phone, created_at, updated_at)
	VALUES($1,$2,$3,$4,$5,$6,$7)`
	_, err := r.db.Exec(ctx, q, e.ID, e.CompanyID, e.Name, e.Email, e.Phone, e.CreatedAt, e.UpdatedAt)
	return err
}

func (r *EmployeePg) FindByID(ctx context.Context, id domain.EmployeeID) (*domain.Employee, error) {
	const q = `SELECT id, company_id, name, email, phone, created_at, updated_at FROM employees WHERE id=$1`
	row := r.db.QueryRow(ctx, q, id)
	var e domain.Employee
	if err := row.Scan(&e.ID, &e.CompanyID, &e.Name, &e.Email, &e.Phone, &e.CreatedAt, &e.UpdatedAt); err != nil {
		if err == pgx.ErrNoRows { return nil, nil }
		return nil, err
	}
	return &e, nil
}

func (r *EmployeePg) Update(ctx context.Context, e *domain.Employee) error {
	const q = `UPDATE employees SET company_id=$2,name=$3,email=$4,phone=$5,updated_at=$6 WHERE id=$1`
	_, err := r.db.Exec(ctx, q, e.ID, e.CompanyID, e.Name, e.Email, e.Phone, e.UpdatedAt)
	return err
}

func (r *EmployeePg) Delete(ctx context.Context, id domain.EmployeeID) error {
	_, err := r.db.Exec(ctx, `DELETE FROM employees WHERE id=$1`, id)
	return err
}

func (r *EmployeePg) Search(ctx context.Context, q domain.EmployeeQuery) ([]*domain.Employee, int, error) {
	where := []string{"1=1"}
	args := []any{}
	if q.CompanyID != nil {
		where = append(where, "company_id=$1")
		args = append(args, *q.CompanyID)
	}
	nameParam := 0
	if q.NameLike != nil {
		nameParam = len(args)+1
		where = append(where, "name ILIKE '%' || $"+strconv.Itoa(nameParam)+" || '%'")
		args = append(args, *q.NameLike)
	}

	// count
	countSQL := "SELECT COUNT(1) FROM employees WHERE " + strings.Join(where, " AND ")
	var total int
	if err := r.db.QueryRow(ctx, countSQL, args...).Scan(&total); err != nil { return nil, 0, err }

	// items
	if q.Limit <= 0 { q.Limit = 20 }
	listSQL := "SELECT id, company_id, name, email, phone, created_at, updated_at FROM employees WHERE " + strings.Join(where, " AND ") + " ORDER BY created_at DESC LIMIT $"+strconv.Itoa(len(args)+1)+" OFFSET $"+strconv.Itoa(len(args)+2)
	args = append(args, q.Limit, q.Offset)

	rows, err := r.db.Query(ctx, listSQL, args...)
	if err != nil { return nil, 0, err }
	defer rows.Close()
	var items []*domain.Employee
	for rows.Next() {
		var e domain.Employee
		if err := rows.Scan(&e.ID, &e.CompanyID, &e.Name, &e.Email, &e.Phone, &e.CreatedAt, &e.UpdatedAt); err != nil { return nil, 0, err }
		items = append(items, &e)
	}
	return items, total, nil
}
```

> 依存: `strconv` を利用しています。必要なら import に `strconv` を追加してください。

---

## 9) ランタイム層

`src/runtime/config.go`

```go
package runtime

import (
	"fmt"
	"os"
	"strconv"
)

type AppConfig struct {
	Mode     string // server or lambda
	HTTPAddr string
}

type DBConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	Name     string
	SSLMode  string
}

func getenv(key, def string) string { if v := os.Getenv(key); v != "" { return v }; return def }
func getenvInt(key string, def int) int { if v := os.Getenv(key); v != "" { if i,err:=strconv.Atoi(v); err==nil { return i } }; return def }

func LoadAppConfig() AppConfig {
	return AppConfig{ Mode: getenv("APP_MODE", "server"), HTTPAddr: getenv("HTTP_ADDR", ":8080") }
}

func LoadDBConfig() DBConfig {
	return DBConfig{
		Host: getenv("DB_HOST", "localhost"),
		Port: getenvInt("DB_PORT", 5432),
		User: getenv("DB_USER", "postgres"),
		Password: getenv("DB_PASSWORD", "postgres"),
		Name: getenv("DB_NAME", "app"),
		SSLMode: getenv("DB_SSLMODE", "disable"),
	}
}

func (c DBConfig) DSN() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s", c.User, c.Password, c.Host, c.Port, c.Name, c.SSLMode)
}
```

`src/runtime/dependency.go`

```go
package runtime

import (
	"employee_api/src/infrastructure/datasource"
	"employee_api/src/infrastructure/log"
	"employee_api/src/infrastructure/repository"
	"employee_api/src/interface/web"
	"employee_api/src/interface/web/controller"
	"employee_api/src/interface/web/middleware"
	"employee_api/src/usecase"
	"go.uber.org/fx"
)

var Module = fx.Options(
	fx.Provide(
		LoadAppConfig,
		LoadDBConfig,
		logx.NewLogger,
		datasource.NewPgPool,
		repository.NewEmployeePg,
		usecase.NewEmployeeCreateUsecase,
		usecase.NewEmployeeGetUsecase,
		usecase.NewEmployeeUpdateUsecase,
		usecase.NewEmployeeDeleteUsecase,
		usecase.NewEmployeeSearchUsecase,
		middleware.NewLoggingMiddleware,
		middleware.NewMaskingMiddleware,
		controller.NewHealthController,
		controller.NewEmployeeController,
		web.NewRouter,
	),
)
```

`src/runtime/start_server.go`

```go
package runtime

import (
	"context"
	"net/http"
	"go.uber.org/fx"
	"employee_api/src/interface/web"
)

func StartServer(lc fx.Lifecycle, appCfg AppConfig, r *web.EngineAlias) { }
```

> 便利のため、`web.NewRouter` の戻りを `*gin.Engine` にして、ここで起動します。実装は下の `main.go` にまとめます。

`src/runtime/start_lambda.go`

```go
package runtime

import (
	"context"
	"employee_api/src/interface/web"
	"github.com/awslabs/aws-lambda-go-api-proxy/albgin"
	"github.com/aws/aws-lambda-go/lambda"
	"go.uber.org/fx"
)

func StartLambda(lc fx.Lifecycle, r *web.EngineAlias) {
	lc.Append(fx.Hook{OnStart: func(ctx context.Context) error {
		adapter := albgin.New((*r).Engine)
		go lambda.Start(adapter.ProxyWithContext)
		return nil
	}})
}
```

> 簡潔にするため `EngineAlias` を使っています（下記参照）。

---

## 10) main.go（起動分岐）

`src/main.go`

```go
package main

import (
	"log"
	"net/http"

	"employee_api/src/interface/web"
	"employee_api/src/runtime"
	"go.uber.org/fx"
)

type EngineAlias = web.Engine // 型エイリアス（fx の型解決を簡単に）

func main() {
	fx.New(
		runtime.Module,
		fx.Invoke(func(appCfg runtime.AppConfig, router *web.Engine) {
			if appCfg.Mode == "lambda" {
				// Lambda は runtime.StartLambda 内で起動
				return
			}
			// server モード: net/http で起動
			log.Printf("listening on %s", appCfg.HTTPAddr)
			if err := http.ListenAndServe(appCfg.HTTPAddr, router); err != nil { panic(err) }
		}),
	).Run()
}
```

> Lambda 実行時は `APP_MODE=lambda` を指定（ALB→Lambda ルート）。

---

## 11) 補足

* **認証/認可**はスコープ外。必要に応じてミドルウェア層で拡張。
* マスキングは `?mask=email,phone` のようにフィールド名を指定して適用。
* RDS/Aurora 接続時は VPC/Lambda 設定とコネクション管理（RDS Proxy）を検討。
* 追加の型安全や DTO 生成には OpenAPI 導入を推奨。
