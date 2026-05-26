// Package consts 定义全项目共享的常量，包括统一错误码体系。
//
// 错误码区间约定：
//
//	0       成功
//	1xxx    参数错误         → HTTP 400
//	2xxx    认证/授权错误     → HTTP 401 / 403
//	3xxx    业务逻辑错误     → HTTP 400 / 409
//	5xxx    服务端错误       → HTTP 500
package consts

import (
	"net/http"

	"github.com/gogf/gf/v2/errors/gcode"
)

// CodeMeta 在 gcode.Detail 中携带 HTTP 状态码。
type CodeMeta struct {
	HTTPStatus int
}

// New 构造一个带 HTTP 状态码的业务错误码。
// 优先以 detail 显式指定为准，否则按 code 段位自动推断。
func New(code int, msg string, status ...int) gcode.Code {
	s := 0
	if len(status) > 0 {
		s = status[0]
	}
	if s == 0 {
		s = HTTPStatusByCode(code)
	}
	return gcode.New(code, msg, CodeMeta{HTTPStatus: s})
}

// HTTPStatusByCode 根据业务错误码段位返回默认 HTTP 状态码。
func HTTPStatusByCode(code int) int {
	switch {
	case code == 0:
		return http.StatusOK
	case code >= 1000 && code < 2000:
		return http.StatusBadRequest
	case code >= 2000 && code < 3000:
		return http.StatusUnauthorized
	case code >= 3000 && code < 4000:
		return http.StatusBadRequest
	case code >= 5000 && code < 6000:
		return http.StatusInternalServerError
	default:
		return http.StatusInternalServerError
	}
}

// ExtractHTTPStatus 从 gcode.Code 中读取 HTTP 状态码。
func ExtractHTTPStatus(c gcode.Code) int {
	if c == nil {
		return http.StatusOK
	}
	if meta, ok := c.Detail().(CodeMeta); ok && meta.HTTPStatus != 0 {
		return meta.HTTPStatus
	}
	return HTTPStatusByCode(c.Code())
}

// 常见错误码定义。各业务模块可自行追加。
var (
	CodeSuccess = gcode.CodeOK

	CodeInvalidParameter = New(1001, "invalid parameter")
	CodeValidationFailed = New(1002, "validation failed")
	CodeMissingParameter = New(1003, "missing required parameter")

	CodeUnauthorized      = New(2001, "unauthorized")
	CodeInvalidToken      = New(2002, "invalid or expired token")
	CodePermissionDenied  = New(2003, "permission denied", http.StatusForbidden)
	CodeAuthHeaderMissing = New(2004, "authorization header missing")

	CodeBusiness    = New(3001, "business error")
	CodeNotFound    = New(3002, "resource not found", http.StatusNotFound)
	CodeConflict    = New(3003, "resource conflict", http.StatusConflict)
	CodeRateLimited = New(3004, "rate limited", http.StatusTooManyRequests)

	CodeInternal   = New(5001, "internal server error")
	CodeDBError    = New(5002, "database error")
	CodeRedisError = New(5003, "redis error")
	CodeMQError    = New(5004, "message queue error")
)
