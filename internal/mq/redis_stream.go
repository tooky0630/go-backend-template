package mq

import (
	"context"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisStream 是基于 Redis Stream 的 MessageQueue 实现。
type RedisStream struct {
	rdb    redis.UniversalClient
	maxLen int64
}

// NewRedisStream 构造一个 Redis Stream 队列。
// maxLen 用于 XADD MAXLEN ~ N，控制 Stream 长度上限，避免无限增长；传 0 不限制。
func NewRedisStream(rdb redis.UniversalClient, maxLen int64) *RedisStream {
	return &RedisStream{rdb: rdb, maxLen: maxLen}
}

// Publish 把 payload 写入 stream。
func (q *RedisStream) Publish(ctx context.Context, stream string, payload map[string]any) (string, error) {
	args := &redis.XAddArgs{
		Stream: stream,
		Values: payload,
	}
	if q.maxLen > 0 {
		args.MaxLen = q.maxLen
		args.Approx = true
	}
	return q.rdb.XAdd(ctx, args).Result()
}

// ensureGroup 幂等地创建消费者组，已存在返回 nil。
func (q *RedisStream) ensureGroup(ctx context.Context, stream, group string, fromNew bool) error {
	start := "0"
	if fromNew {
		start = "$"
	}
	err := q.rdb.XGroupCreateMkStream(ctx, stream, group, start).Err()
	if err != nil && !isBusyGroup(err) {
		return err
	}
	return nil
}

func isBusyGroup(err error) bool {
	return err != nil && err.Error() == "BUSYGROUP Consumer Group name already exists"
}

// Subscribe 阻塞读取 stream 中属于该组的消息。
func (q *RedisStream) Subscribe(ctx context.Context, stream string, opt SubscribeOption, h Handler) error {
	if opt.Group == "" || opt.Consumer == "" {
		return errors.New("mq: Group and Consumer are required")
	}
	if opt.Count == 0 {
		opt.Count = 10
	}
	if err := q.ensureGroup(ctx, stream, opt.Group, opt.StartFromNew); err != nil {
		return err
	}

	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		res, err := q.rdb.XReadGroup(ctx, &redis.XReadGroupArgs{
			Group:    opt.Group,
			Consumer: opt.Consumer,
			Streams:  []string{stream, ">"},
			Count:    opt.Count,
			Block:    time.Duration(opt.BlockMillis) * time.Millisecond,
		}).Result()
		if err != nil {
			if errors.Is(err, redis.Nil) || errors.Is(err, context.Canceled) {
				continue
			}
			return err
		}

		for _, s := range res {
			for _, msg := range s.Messages {
				m := Message{
					ID:      msg.ID,
					Stream:  s.Stream,
					Group:   opt.Group,
					Payload: msg.Values,
				}
				if err := h(ctx, m); err != nil {
					// 不 ACK，由 Reclaim 兜底
					continue
				}
				_ = q.Ack(ctx, stream, opt.Group, msg.ID)
			}
		}
	}
}

// Ack 显式 ACK。
func (q *RedisStream) Ack(ctx context.Context, stream, group, id string) error {
	return q.rdb.XAck(ctx, stream, group, id).Err()
}

// Reclaim 通过 XAUTOCLAIM 收回超时未 ACK 的 pending 消息并交由 h 处理。
// minIdleMillis 是认领最小空闲时间（毫秒），通常 >= 单次处理预期耗时。
func (q *RedisStream) Reclaim(ctx context.Context, stream, group, consumer string, minIdleMillis int64, h Handler) error {
	start := "0-0"
	for {
		msgs, next, err := q.rdb.XAutoClaim(ctx, &redis.XAutoClaimArgs{
			Stream:   stream,
			Group:    group,
			Consumer: consumer,
			MinIdle:  time.Duration(minIdleMillis) * time.Millisecond,
			Start:    start,
			Count:    100,
		}).Result()
		if err != nil {
			return err
		}

		for _, msg := range msgs {
			m := Message{
				ID:      msg.ID,
				Stream:  stream,
				Group:   group,
				Payload: msg.Values,
			}
			if err := h(ctx, m); err != nil {
				continue
			}
			_ = q.Ack(ctx, stream, group, msg.ID)
		}

		if next == "0-0" || next == "" {
			return nil
		}
		start = next
	}
}

// Close 释放底层连接。
func (q *RedisStream) Close() error { return q.rdb.Close() }
