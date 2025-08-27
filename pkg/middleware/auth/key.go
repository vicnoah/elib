package auth

import (
	"context"

	"github.com/vicnoah/elib/pkg/constant"
)

// Key key认证
type Key struct {
	APPID     string // appid
	APPSecret string // appsecret
}

// GetRequestMetadata 获取当前认证请求所需的认证元数据
func (k *Key) GetRequestMetadata(ctx context.Context, uri ...string) (map[string]string, error) {
	md := make(map[string]string, 2)
	md[constant.MDHeaderAPPID] = k.APPID
	md[constant.MDHeaderAPPSecret] = k.APPSecret

	return md, nil
}

// RequireTransportSecurity 是否需要基于TLS认证进行安全传输
func (k *Key) RequireTransportSecurity() bool {
	return true
}
