// Package observability 提供 OpenTelemetry 链路追踪初始化。
package observability

import (
	"context"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"

	"github.com/gogf/gf/v2/frame/g"
)

// Shutdown 用于在服务停止时关闭 tracer provider。
type Shutdown func(context.Context) error

// Init 根据 config.otel.* 初始化 OTel 链路追踪。
// 若 otel.enabled = false 返回 no-op shutdown。
func Init(ctx context.Context) (Shutdown, error) {
	cfg := g.Cfg()
	if !cfg.MustGet(ctx, "otel.enabled", false).Bool() {
		return func(context.Context) error { return nil }, nil
	}

	endpoint := cfg.MustGet(ctx, "otel.endpoint", "127.0.0.1:4317").String()
	serviceName := cfg.MustGet(ctx, "otel.serviceName", "go-backend-template").String()

	exporter, err := otlptracegrpc.New(ctx,
		otlptracegrpc.WithEndpoint(endpoint),
		otlptracegrpc.WithInsecure(),
	)
	if err != nil {
		return nil, err
	}

	res, err := resource.New(ctx,
		resource.WithAttributes(semconv.ServiceName(serviceName)),
	)
	if err != nil {
		return nil, err
	}

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(res),
	)
	otel.SetTracerProvider(tp)

	return tp.Shutdown, nil
}
