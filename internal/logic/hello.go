package logic

import (
	"context"

	"github.com/tooky0630/go-backend-template/internal/service"
)

func init() {
	service.RegisterHello(&sHello{})
}

type sHello struct{}

// Greet 返回问候语。
func (s *sHello) Greet(_ context.Context, name string) (string, error) {
	return "hello, " + name, nil
}
