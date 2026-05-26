// Package middleware 内置 HTTP 中间件集合。
package middleware

import (
	"net/http"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	"github.com/tooky0630/go-backend-template/internal/consts"
)

// Envelope 是统一响应结构，code=0 表示成功。
type Envelope struct {
	Code    int         `json:"code"    dc:"业务码，0 为成功"`
	Message string      `json:"message" dc:"消息，便于人读"`
	Data    interface{} `json:"data"    dc:"业务数据"`
}

// Response 中间件统一封装所有 handler 的返回为 Envelope，
// 并根据 gcode 段位推断 HTTP 状态码。
func Response(r *ghttp.Request) {
	r.Middleware.Next()

	if r.Response.BufferLength() > 0 {
		return
	}

	var (
		err = r.GetError()
		res = r.GetHandlerResponse()
	)

	if err != nil {
		code := gerror.Code(err)
		if code == gcode.CodeNil {
			code = consts.CodeInternal
		}
		status := consts.ExtractHTTPStatus(code)

		// 隐藏内部错误细节给前端，但保留服务器日志
		msg := code.Message()
		if status >= http.StatusInternalServerError {
			g.Log().Errorf(r.Context(), "%+v", err)
		} else {
			msg = err.Error()
		}

		r.Response.WriteStatus(status, Envelope{
			Code:    code.Code(),
			Message: msg,
			Data:    nil,
		})
		return
	}

	r.Response.WriteJson(Envelope{
		Code:    consts.CodeSuccess.Code(),
		Message: "success",
		Data:    res,
	})
}
