// Package hello 是 controller 层手写示例。
// 通常此目录由 `gf gen ctrl` 自动生成，参考 CLAUDE.md 的 gf-gen 工作流。
package hello

import (
	"context"

	"github.com/tooky0630/go-backend-template/api/hello/v1"
	"github.com/tooky0630/go-backend-template/internal/logic/hello"
	"github.com/tooky0630/go-backend-template/internal/service"
)

// ControllerV1 处理 hello v1 接口。
type ControllerV1 struct{}

// NewV1 构造 V1 控制器，并注入默认实现到 service。
func NewV1() *ControllerV1 {
	service.RegisterHello(hello.New())
	return &ControllerV1{}
}

// Hello 处理 GET /api/v1/hello。
func (c *ControllerV1) Hello(ctx context.Context, req *v1.HelloReq) (*v1.HelloRes, error) {
	greeting, err := service.Hello().Greet(ctx, req.Name)
	if err != nil {
		return nil, err
	}
	return &v1.HelloRes{Greeting: greeting}, nil
}
