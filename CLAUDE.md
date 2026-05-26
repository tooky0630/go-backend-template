# CLAUDE.md

## 项目概述

基于 GoFrame v2 的 Go 后端服务，面向生产级 HTTP API 服务。

## 技术栈

| 组件 | 选型 |
|------|------|
| Web 框架 | GoFrame v2 |
| ORM | gdb（内置） |
| 配置 | config.yaml + gf.{env} 环境变量覆盖 |
| 日志 | glog（内置，与 gctx 打通自动带 traceId） |
| 参数校验 | gvalid（内置，通过 Req 结构体自动校验绑定） |
| 缓存 | gcache + Redis |
| 限流 | glimiter（内置） |
| API 文档 | 运行时 Swagger + /api.json（不生成静态文件） |
| 数据库迁移 | goose（Go 迁移 + SQL 迁移） |
| 消息队列 | 轻量接口抽象，默认 Redis Stream 实现 |
| 文件存储 | minio-go S3 适配层 |
| 容器化 | 多阶段构建 + alpine 最终镜像 |
| CI | GitHub Actions |
| 可观测性 | /health, /ready, /metrics (Prometheus), OpenTelemetry |

## 目录结构

```
.
├── api/                  # API 接口定义（Req/Res 结构体 + 路由分组）
│   └── file              # 领域名
│       └── v1/           # 版本化接口
├── internal/
│   ├── cmd/              # 命令行入口（serve / migrate 子命令）
│   ├── controller/       # 控制器（调用 service，处理 HTTP 请求）
│   ├── service/          # 业务逻辑接口
│   ├── dao/              # 数据访问对象（gf gen dao 自动生成）
│   ├── model/            # 数据模型
│   │   ├── entity/       # 数据库实体（gf gen dao 自动生成）
│   │   └── do/           # 数据操作对象（gf gen dao 自动生成）
│   ├── middleware/       # 中间件
│   └── logic/            # service 接口实现
├── manifest/
│   └── config/           # 配置文件（config.yaml）
├── migrations/           # goose 迁移文件
├── tests/                
│   └── integrations/     # 集成测试用例
├── Dockerfile
├── docker-compose.yml
├── Makefile
├── main.go
└── go.mod
```

## LSP 使用规范

Go 符号操作优先使用 LSP，不要用 Grep：
- 查找函数定义 → LSP(operation: "goToDefinition")
- 查找所有引用 → LSP(operation: "findReferences")
- 查看类型信息 → LSP(operation: "hover")
- 获取诊断信息 → LSP(operation: "diagnostics")

只有在搜索注释文本、字符串内容或正则模式时才用 Grep。

## 分层约定

- **api** 定义接口：Req/Res 结构体 + g.Meta 路由元数据
- **controller** 调用 service，不包含业务逻辑
- **service** 定义业务接口（interface），**logic** 实现接口
- **dao** / **model/entity** / **model/do** 由 gf gen dao 自动生成，禁止手动修改

## logic 包结构规范

logic 包采用**扁平结构**，每个 service 接口的实现直接平铺在 `internal/logic/` 目录下，不使用子包。

每个实现文件的结构：

```go
package logic

import "github.com/tooky0630/go-backend-template/internal/service"

func init() {
    service.RegisterXxx(&sXxx{})
}

type sXxx struct{}

// 实现 service.IXxx 接口的方法...
```

**关键规则**：
- 文件名以领域命名（如 `hello.go`、`user.go`），与 service 接口对应
- 每个文件包含一个 `init()` 函数，调用 `service.RegisterXxx()` 完成注册
- 实现结构体为小写导出（`sXxx`），方法绑定在指针接收者上
- `logic.go` 由 `gf gen service` 自动生成维护，不需要手动编辑
- 新增 service 实现时，直接在 `logic/` 下新建文件即可，`gf gen service` 会自动更新 `logic.go`

## API 设计规范

- 路径前缀 `/api/v1/`，资源名用复数
- 统一响应格式：`{"code": 0, "message": "success", "data": {}}`
- 错误码区间：1xxx 参数错误 → 400，2xxx 认证错误 → 401，3xxx 业务逻辑错误 → 400，5xxx 服务端错误 → 500
- 基于 gcode 定义错误，扩展支持 HTTP 状态码映射
- 中间件统一处理校验错误转错误码和响应格式化

## 编码规范（必须遵守）

- 所有 error 必须显式处理，禁止 `_ = err`
- 新接口必须附带 mock（使用 mockgen）
- 表结构变更必须通过migrate工作流生成 migration 文件
- 禁止在 handler 层直接操作数据库
- 公开函数必须有 godoc 注释
- 错误处理：controller 层用 gcode 返回统一错误，service 层返回 error
- 所有 gcode 统一定义在 `internal/consts/error.go`
- controller 中的 handler 统一通过命令`go tool gf gen ctrl`根据Req/Res结构生成，除非部分生成handler不适合的情况才手写
- service 接口定义在 `internal/service/`，实现放在 `internal/logic/`

## 测试要求
- 单元测试覆盖率 > 80%
- 运行: `go test ./... -race -cover`
- 集成测试在 `tests/integration/` 目录

## gf-gen 工作流

当修改 api 层接口定义后，执行代码生成：

```bash
# 生成 controller 和 service 接口（依据 api 层定义）
go tool gf gen ctrl
go tool gf gen service
```

> **触发时机**：每次修改 api/*.go 中的 Req/Res 结构体或路由定义后，必须运行以上两个命令。
> go.mod 中通过 go tool 管理 gf 版本，确保团队一致。

## migrate 工作流

迁移入口在服务 `main.go` 中通过 `gcmd` 子命令执行，复用配置文件的数据库连接。

```bash
# 创建迁移（生成 up.sql 和 down.sql）
go tool goose -dir migrations create <name> sql

# 执行迁移（通过服务子命令）
go run . migrate up
go run . migrate down
go run . migrate status
```

> **关键规则**：执行 `migrate up` 或 `migrate down` 后，必须立即运行 `go tool gf gen dao`，确保 dao/model 层与数据库 schema 同步。

go tool 管理的工具版本在 go.mod 中统一声明，禁止使用 @latest。