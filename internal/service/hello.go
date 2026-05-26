// Package service 定义业务接口，logic 包提供实现。
package service

import "context"

// IHello 是 hello 域的业务接口。
type IHello interface {
	Greet(ctx context.Context, name string) (string, error)
}

var localHello IHello

// Hello 返回当前注册的实现。
func Hello() IHello { return localHello }

// RegisterHello 注入实现，通常在 logic 包 init 中调用。
func RegisterHello(i IHello) { localHello = i }
