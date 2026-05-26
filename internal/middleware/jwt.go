package middleware

import (
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	"github.com/tooky0630/go-backend-template/internal/consts"
)

const (
	// CtxKeyJWTClaims 存放校验后的 jwt.Claims。
	CtxKeyJWTClaims = "JWTClaims"
	// CtxKeyUserID 存放用户 ID。
	CtxKeyUserID = "UserID"
)

// Claims 是默认载荷结构，业务可在 logic 层扩展。
type Claims struct {
	UserID string   `json:"uid"`
	Scopes []string `json:"scopes,omitempty"`
	jwt.RegisteredClaims
}

// JWTConfig 描述签发与校验所需配置。
type JWTConfig struct {
	Secret          string
	Issuer          string
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
}

// LoadJWTConfig 从 gcfg 读取配置。
func LoadJWTConfig(r *ghttp.Request) JWTConfig {
	c := g.Cfg()
	ctx := r.Context()
	return JWTConfig{
		Secret:          c.MustGet(ctx, "jwt.secret").String(),
		Issuer:          c.MustGet(ctx, "jwt.issuer", "go-backend-template").String(),
		AccessTokenTTL:  c.MustGet(ctx, "jwt.accessTokenTTL", "2h").Duration(),
		RefreshTokenTTL: c.MustGet(ctx, "jwt.refreshTokenTTL", "168h").Duration(),
	}
}

// JWT 中间件：校验 Authorization: Bearer <token>，将 Claims 注入 ctx。
// 业务侧可通过 r.GetCtxVar(CtxKeyUserID) 获取当前用户。
func JWT(r *ghttp.Request) {
	header := r.Header.Get("Authorization")
	if header == "" {
		r.SetError(gerror.NewCode(consts.CodeAuthHeaderMissing))
		return
	}

	parts := strings.SplitN(header, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		r.SetError(gerror.NewCode(consts.CodeInvalidToken))
		return
	}

	cfg := LoadJWTConfig(r)
	claims := &Claims{}
	tok, err := jwt.ParseWithClaims(parts[1], claims, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrTokenSignatureInvalid
		}
		return []byte(cfg.Secret), nil
	}, jwt.WithIssuer(cfg.Issuer))
	if err != nil || !tok.Valid {
		r.SetError(gerror.NewCode(consts.CodeInvalidToken))
		return
	}

	r.SetCtxVar(CtxKeyJWTClaims, claims)
	r.SetCtxVar(CtxKeyUserID, claims.UserID)
	r.Middleware.Next()
}
