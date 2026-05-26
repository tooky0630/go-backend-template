package middleware

import (
	"sync"

	"golang.org/x/time/rate"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	"github.com/tooky0630/go-backend-template/internal/consts"
)

// limiterRegistry 维护每个键（IP 或用户 ID）的令牌桶限流器。
type limiterRegistry struct {
	mu       sync.Mutex
	limiters map[string]*rate.Limiter
	rps      rate.Limit
	burst    int
}

var defaultLimiter = &limiterRegistry{
	limiters: make(map[string]*rate.Limiter),
}

func (lr *limiterRegistry) get(key string) *rate.Limiter {
	lr.mu.Lock()
	defer lr.mu.Unlock()
	if l, ok := lr.limiters[key]; ok {
		return l
	}
	l := rate.NewLimiter(lr.rps, lr.burst)
	lr.limiters[key] = l
	return l
}

// RateLimit 中间件：从 config.ratelimit 读取阈值，对每个 IP 限流。
// 阈值修改后需重启服务生效。
func RateLimit(r *ghttp.Request) {
	cfg := g.Cfg()
	if !cfg.MustGet(r.Context(), "ratelimit.enabled", true).Bool() {
		r.Middleware.Next()
		return
	}

	if defaultLimiter.rps == 0 {
		defaultLimiter.rps = rate.Limit(cfg.MustGet(r.Context(), "ratelimit.rate", 100).Float64())
		defaultLimiter.burst = cfg.MustGet(r.Context(), "ratelimit.burst", 200).Int()
	}

	key := r.GetRemoteIp()
	if !defaultLimiter.get(key).Allow() {
		r.SetError(gerror.NewCode(consts.CodeRateLimited))
		return
	}
	r.Middleware.Next()
}
