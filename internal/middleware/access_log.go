package middleware

import (
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

// AccessLog 中间件：记录每个请求的方法、路径、状态、耗时。
func AccessLog(r *ghttp.Request) {
	start := time.Now()
	r.Middleware.Next()
	cost := time.Since(start)

	g.Log().Infof(r.Context(),
		"%s %s %d %s %s",
		r.Method,
		r.URL.Path,
		r.Response.Status,
		r.GetRemoteIp(),
		cost,
	)
}
