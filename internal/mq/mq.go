// Package mq 定义消息队列的最小抽象接口，与默认 Redis Stream 实现。
//
// 业务代码只依赖 MessageQueue 接口，未来替换为 Kafka/NATS 时无需改动调用方。
package mq

import "context"

// Message 是一条队列消息。
type Message struct {
	ID      string            `json:"id"`
	Stream  string            `json:"stream"`
	Group   string            `json:"group,omitempty"`
	Payload map[string]any    `json:"payload"`
	Header  map[string]string `json:"header,omitempty"`
}

// Handler 由消费者实现，返回 nil 表示成功，框架会自动 ACK。
type Handler func(ctx context.Context, m Message) error

// SubscribeOption 配置消费者行为。
type SubscribeOption struct {
	Group        string // 消费者组名
	Consumer     string // 消费者名（同组唯一）
	Count        int64  // 单次拉取条数
	BlockMillis  int64  // 阻塞读毫秒数，0 表示非阻塞
	StartFromNew bool   // 新建组时从 $ 开始（仅消费新消息）
}

// MessageQueue 是消息队列的核心接口。
type MessageQueue interface {
	// Publish 发布一条消息到 stream，返回消息 ID。
	Publish(ctx context.Context, stream string, payload map[string]any) (string, error)

	// Subscribe 启动消费者，阻塞至 ctx 取消。
	// 实现需保证消息处理失败时不 ACK，由 Reclaim 兜底。
	Subscribe(ctx context.Context, stream string, opt SubscribeOption, h Handler) error

	// Ack 显式确认一条消息。多数场景由 Subscribe 自动调用。
	Ack(ctx context.Context, stream, group, id string) error

	// Reclaim 把超时未 ACK 的 pending 消息认领给 consumer 处理。
	// 用于消费者 crash 后的故障转移，通常由独立 goroutine 定期调用。
	Reclaim(ctx context.Context, stream, group, consumer string, minIdleMillis int64, h Handler) error

	// Close 释放底层连接。
	Close() error
}
