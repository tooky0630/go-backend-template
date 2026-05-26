// Package hello 实现 service.IHello。
package hello

import "context"

type sHello struct{}

// New 构造默认实现。
func New() *sHello { return &sHello{} }

// Greet 返回问候语。
func (s *sHello) Greet(_ context.Context, name string) (string, error) {
	return "hello, " + name, nil
}
