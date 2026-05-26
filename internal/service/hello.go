// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
)

type (
	IHello interface {
		// Greet 返回问候语。
		Greet(_ context.Context, name string) (string, error)
	}
)

var (
	localHello IHello
)

func Hello() IHello {
	if localHello == nil {
		panic("implement not found for interface IHello, forgot register?")
	}
	return localHello
}

func RegisterHello(i IHello) {
	localHello = i
}
