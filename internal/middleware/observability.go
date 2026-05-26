package middleware

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

// RegisterObservability 注册不经过业务中间件链的可观测端点：
// /health（liveness）、/ready（readiness）、/metrics（Prometheus）。
func RegisterObservability(s *ghttp.Server) {
	s.BindHandler("GET:/health", func(r *ghttp.Request) {
		r.Response.WriteJsonExit(map[string]string{"status": "ok"})
	})

	s.BindHandler("GET:/ready", func(r *ghttp.Request) {
		ctx := r.Context()
		if err := g.DB().PingMaster(); err != nil {
			r.Response.WriteStatusExit(http.StatusServiceUnavailable, map[string]string{
				"status": "db_unhealthy",
				"error":  err.Error(),
			})
			return
		}
		if _, err := g.Redis().Do(ctx, "PING"); err != nil {
			r.Response.WriteStatusExit(http.StatusServiceUnavailable, map[string]string{
				"status": "redis_unhealthy",
				"error":  err.Error(),
			})
			return
		}
		r.Response.WriteJsonExit(map[string]string{"status": "ready"})
	})

	s.BindHandler("GET:/metrics", func(r *ghttp.Request) {
		promhttp.Handler().ServeHTTP(r.Response.Writer, r.Request)
	})
}
