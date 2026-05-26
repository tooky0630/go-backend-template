// Package v1 是 hello 域的 v1 接口定义。
//
// 通过 g.Meta 把路由元信息绑定到 Req 上，配合 gf gen ctrl 自动生成 controller 骨架。
package v1

import "github.com/gogf/gf/v2/frame/g"

// HelloReq 示例：GET /api/v1/hello?name=world
type HelloReq struct {
	g.Meta `path:"/hello" method:"GET" tags:"Hello" summary:"Greet"`
	Name   string `v:"required|min-length:1#姓名不能为空|姓名至少 1 个字符" dc:"被问候者"`
}

// HelloRes 示例响应。
type HelloRes struct {
	Greeting string `json:"greeting"`
}
