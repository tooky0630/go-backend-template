package middleware

import (
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/util/guid"
)

const (
	// HeaderTraceID 是请求/响应头中的 trace id 字段。
	HeaderTraceID = "X-Trace-Id"
	// CtxKeyTraceID 是 logger.ctxKeys 中读取的键名，与 config.yaml 对齐。
	CtxKeyTraceID = "TraceId"
)

// TraceID 中间件：若请求未带 X-Trace-Id 则生成一个，写回响应头并注入 ctx。
// glog 通过 ctxKeys 配置自动把 TraceId 输出到每条日志。
func TraceID(r *ghttp.Request) {
	traceID := r.Header.Get(HeaderTraceID)
	if traceID == "" {
		traceID = guid.S()
	}
	r.Response.Header().Set(HeaderTraceID, traceID)
	r.SetCtxVar(CtxKeyTraceID, traceID)
	r.Middleware.Next()
}
