package cmd

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gcmd"

	"github.com/tooky0630/go-backend-template/internal/controller/hello"
	"github.com/tooky0630/go-backend-template/internal/middleware"
	"github.com/tooky0630/go-backend-template/internal/observability"
)

// Main 是默认子命令，启动 HTTP 服务。
var Main = gcmd.Command{
	Name:  "main",
	Usage: "main",
	Brief: "Start the HTTP server",
	Func: func(ctx context.Context, _ *gcmd.Parser) error {
		shutdown, err := observability.Init(ctx)
		if err != nil {
			return err
		}
		defer func() { _ = shutdown(context.Background()) }()

		s := g.Server()

		s.Group("/", func(group *ghttp.RouterGroup) {
			group.Middleware(
				middleware.Recovery,
				middleware.TraceID,
				middleware.CORS,
				middleware.AccessLog,
				middleware.RateLimit,
				middleware.Response,
			)
			group.Group("/api/v1", func(v1 *ghttp.RouterGroup) {
				v1.Bind(hello.NewV1())
			})
		})

		middleware.RegisterObservability(s)

		s.Run()
		return nil
	},
}
