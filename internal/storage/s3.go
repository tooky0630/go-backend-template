// Package storage 封装对象存储客户端，默认基于 minio-go，
// 通过 endpoint 配置同时兼容 AWS S3 / MinIO / 阿里云 OSS。
package storage

import (
	"context"
	"io"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"

	"github.com/gogf/gf/v2/frame/g"
)

// Config 描述对象存储连接参数。
type Config struct {
	Endpoint  string
	AccessKey string
	SecretKey string
	UseSSL    bool
	Region    string
	Bucket    string
}

// LoadConfig 从 gcfg 读取 storage.* 配置。
func LoadConfig(ctx context.Context) Config {
	c := g.Cfg()
	return Config{
		Endpoint:  c.MustGet(ctx, "storage.endpoint").String(),
		AccessKey: c.MustGet(ctx, "storage.accessKey").String(),
		SecretKey: c.MustGet(ctx, "storage.secretKey").String(),
		UseSSL:    c.MustGet(ctx, "storage.useSSL", false).Bool(),
		Region:    c.MustGet(ctx, "storage.region", "us-east-1").String(),
		Bucket:    c.MustGet(ctx, "storage.bucket", "default").String(),
	}
}

// Client 是对象存储客户端，封装常用操作。
type Client struct {
	c   *minio.Client
	cfg Config
}

// New 构造 Client。
func New(cfg Config) (*Client, error) {
	mc, err := minio.New(cfg.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""),
		Secure: cfg.UseSSL,
		Region: cfg.Region,
	})
	if err != nil {
		return nil, err
	}
	return &Client{c: mc, cfg: cfg}, nil
}

// Put 上传对象，size < 0 时由 SDK 自动 chunked upload。
func (cli *Client) Put(ctx context.Context, key string, r io.Reader, size int64, contentType string) error {
	_, err := cli.c.PutObject(ctx, cli.cfg.Bucket, key, r, size, minio.PutObjectOptions{
		ContentType: contentType,
	})
	return err
}

// Get 下载对象。
func (cli *Client) Get(ctx context.Context, key string) (io.ReadCloser, error) {
	obj, err := cli.c.GetObject(ctx, cli.cfg.Bucket, key, minio.GetObjectOptions{})
	if err != nil {
		return nil, err
	}
	return obj, nil
}

// Delete 删除对象。
func (cli *Client) Delete(ctx context.Context, key string) error {
	return cli.c.RemoveObject(ctx, cli.cfg.Bucket, key, minio.RemoveObjectOptions{})
}

// PresignGet 生成下载预签名 URL（默认 15min 有效）。
func (cli *Client) PresignGet(ctx context.Context, key string, expirySeconds int64) (string, error) {
	if expirySeconds <= 0 {
		expirySeconds = 900
	}
	u, err := cli.c.PresignedGetObject(ctx, cli.cfg.Bucket, key,
		time.Duration(expirySeconds)*time.Second, nil)
	if err != nil {
		return "", err
	}
	return u.String(), nil
}
