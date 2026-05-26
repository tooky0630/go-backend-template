package cmd

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcmd"
	"github.com/pressly/goose/v3"
)

// migrationsFS 由 main 包通过 SetMigrationsFS 注入，承载 //go:embed 的迁移文件。
var migrationsFS fs.FS

// SetMigrationsFS 注入迁移文件 FS。必须在 cmd 执行前调用。
func SetMigrationsFS(f fs.FS) { migrationsFS = f }

// Migrate 子命令：通过服务入口执行 goose 迁移，复用 manifest/config 的数据库配置。
var Migrate = gcmd.Command{
	Name:  "migrate",
	Usage: "migrate <up|down|status|version>",
	Brief: "Run database migrations using goose",
	Func: func(ctx context.Context, parser *gcmd.Parser) error {
		args := parser.GetArgAll()
		if len(args) < 2 {
			return gerror.New("usage: migrate <up|down|status|version>")
		}
		action := args[1]

		db, err := openSQLDB(ctx)
		if err != nil {
			return err
		}
		defer func() { _ = db.Close() }()

		goose.SetBaseFS(migrationsFS)
		if err := goose.SetDialect("postgres"); err != nil {
			return gerror.Wrap(err, "set goose dialect")
		}

		switch action {
		case "up":
			return goose.UpContext(ctx, db, ".")
		case "down":
			return goose.DownContext(ctx, db, ".")
		case "status":
			return goose.StatusContext(ctx, db, ".")
		case "version":
			_, err := goose.GetDBVersionContext(ctx, db)
			return err
		default:
			return gerror.Newf("unknown action: %s", action)
		}
	},
}

// openSQLDB 通过 GoFrame gdb 获取配置后构建 *sql.DB 供 goose 使用，避免重复维护 DSN。
func openSQLDB(ctx context.Context) (*sql.DB, error) {
	cfg, err := gdb.GetConfigGroup(gdb.DefaultGroupName)
	if err != nil {
		return nil, gerror.Wrap(err, "load db config")
	}
	if len(cfg) == 0 {
		return nil, gerror.New("empty default database config")
	}
	c := cfg[0]
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		c.User, c.Pass, c.Host, c.Port, c.Name)
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, gerror.Wrap(err, "open sql db")
	}
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, gerror.Wrap(err, "ping db")
	}
	g.Log().Infof(ctx, "migrate connected to %s/%s", c.Host, c.Name)
	return db, nil
}
