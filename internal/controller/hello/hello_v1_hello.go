package hello

import (
	"context"

	"github.com/tooky0630/go-backend-template/api/hello/v1"
	"github.com/tooky0630/go-backend-template/internal/service"
)

func (c *ControllerV1) Hello(ctx context.Context, req *v1.HelloReq) (res *v1.HelloRes, err error) {
	greeting, err := service.Hello().Greet(ctx, req.Name)
	if err != nil {
		return nil, err
	}
	return &v1.HelloRes{Greeting: greeting}, nil
}
