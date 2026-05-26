# Migrations

放置 goose 迁移文件，命名格式：`<version>_<name>.sql`。

创建新迁移：

```bash
go tool goose -dir migrations create <name> sql
```

执行迁移（通过服务子命令，复用 manifest/config/config.yaml 的数据库配置）：

```bash
go run . migrate up
go run . migrate down
go run . migrate status
```
