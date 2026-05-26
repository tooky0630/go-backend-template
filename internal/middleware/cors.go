package middleware

import (
	"github.com/gogf/gf/v2/net/ghttp"
)

// CORS 中间件：默认放行所有源，团队可按需收紧。
func CORS(r *ghttp.Request) {
	opts := r.Response.DefaultCORSOptions()
	r.Response.CORS(opts)
	r.Middleware.Next()
}
