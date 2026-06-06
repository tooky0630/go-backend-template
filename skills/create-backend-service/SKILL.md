---
name: create-backend-service
description: 从 go-backend-template 模板创建新的 Go 后端项目。当用户说"创建项目"、"新建服务"、"scaffold"、"init"、"initialize a new project"时使用。
---

## Purpose

使用 `go run` 命令从 go-backend-template 脚手架生成一个新的 Go 后端服务项目。模板从 GitHub archive 下载，所有文件中 `go-backend-template` 会被替换为用户指定的 AppName，包括模块路径、配置文件、CI 标签等。

## Trigger Conditions

- 用户明确要求创建一个新的 Go 后端项目或服务
- 用户使用关键词：创建项目、新建服务、脚手架、scaffold、init、initialize
- 用户说"帮我创建一个 xxx 服务"

## Constraints

- Always 在执行 `create` 命令前，确认用户的目标目录名和 AppName
- Always 验证 AppName 合法（字母开头，仅含字母/数字/连字符/下划线，长度 1-64）
- Always 在非 `.` 模式下检查目标目录是否已存在
- Never 在已有 `go.mod` 的目录中使用 `.` 模式
- Never 修改模板项目的源代码，脚手架工具零外部依赖仅用 Go 标准库

## Output Format

生成的模块路径：`github.com/tooky0630/<AppName>`

## Examples

**创建到新目录：**
```
用户: 创建一个 user-service 服务
Agent: 执行 go run github.com/tooky0630/go-backend-template/cli@latest create user-service
结果: 在当前目录下创建 user-service/，AppName = user-service
```

**就地创建：**
```
用户: 在当前目录初始化项目
Agent: 执行 go run github.com/tooky0630/go-backend-template/cli@latest create .
结果: 用当前目录名作为 AppName，就地生成所有文件
```

## Notes

- 模板保留了 `.claude/` 和 `.github/` 作为样例配置，用户可按需修改
- `cli/`、`logs/`、`bin/` 不会出现在生成的项目中
- 生成后提醒用户执行：`cd <dir> && make dev`
