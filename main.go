package main

import (
	_ "github.com/tooky0630/go-backend-template/internal/logic"

	"context"
	"embed"

	"github.com/gogf/gf/v2/os/gcmd"

	"github.com/tooky0630/go-backend-template/internal/cmd"
)

//go:embed all:migrations
var migrationsFS embed.FS

func main() {
	cmd.SetMigrationsFS(migrationsFS)

	root := gcmd.Command{
		Name:        "app",
		Brief:       "go-backend-template",
		Description: "GoFrame v2 production-grade backend service",
	}
	if err := root.AddCommand(&cmd.Main, &cmd.Migrate); err != nil {
		panic(err)
	}
	root.Run(context.Background())
}
