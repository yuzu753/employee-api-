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