SHELL := /bin/bash
APP   := go-backend-template

.PHONY: help dev down logs lint fmt vet test test-race build image migrate-create migrate-up migrate-down migrate-status gen-ctrl gen-service gen-dao tidy

help: ## Show this help.
	@awk 'BEGIN {FS = ":.*##"; printf "Usage:\n  make \033[36m<target>\033[0m\n\nTargets:\n"} /^[a-zA-Z_-]+:.*?##/ { printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2 }' $(MAKEFILE_LIST)

# ----- 本地开发 -----

dev: ## 启动本地完整环境（app + postgres + redis + minio）。
	docker compose up --build

down: ## 停止并清理本地环境。
	docker compose down -v

logs: ## 查看 app 日志。
	docker compose logs -f app

# ----- 代码质量 -----

fmt: ## 格式化全部代码。
	go tool goimports -w .
	go tool gofumpt -w .

vet: ## 静态分析。
	go vet ./...

lint: ## 全量 lint。
	go tool golangci-lint run ./...

tidy: ## 同步依赖。
	go mod tidy

# ----- 测试 -----

test: ## 单元测试。
	go test ./... -count=1

test-race: ## 单元测试 + race 检测 + 覆盖率。
	go test ./... -race -cover -count=1

# ----- 构建 -----

build: ## 编译二进制到 bin/$(APP)。
	go build -trimpath -ldflags="-s -w" -o bin/$(APP) .

image: ## 构建容器镜像。
	docker build -t $(APP):dev .

# ----- 数据库迁移 -----

migrate-create: ## 创建新迁移：make migrate-create name=add_users。
	@test -n "$(name)" || (echo "usage: make migrate-create name=<name>" && exit 1)
	go tool goose -dir migrations create $(name) sql

migrate-up: ## 升级到最新版本（通过服务子命令，复用配置）。
	go run . migrate up

migrate-down: ## 回滚最近一次迁移。
	go run . migrate down

migrate-status: ## 查看迁移状态。
	go run . migrate status

# ----- 代码生成 -----

gen-ctrl: ## 根据 api 层生成 controller 骨架。
	go tool gf gen ctrl

gen-service: ## 根据 logic 层生成 service 接口。
	go tool gf gen service

gen-dao: ## 根据数据库生成 dao/model/entity/do（必须在 migrate 后执行）。
	go tool gf gen dao
