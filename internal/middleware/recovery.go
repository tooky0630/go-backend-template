package middleware

import (
	"runtime/debug"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	"github.com/tooky0630/go-backend-template/internal/consts"
)

// Recovery 捕获 handler panic，转为 5xxx 内部错误。
func Recovery(r *ghttp.Request) {
	defer func() {
		if rec := recover(); rec != nil {
			g.Log().Errorf(r.Context(),
				"panic recovered: %v\n%s", rec, debug.Stack())
			r.SetError(gerror.NewCode(consts.CodeInternal))
		}
	}()
	r.Middleware.Next()
}
