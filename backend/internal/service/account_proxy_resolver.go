package service

import (
	"context"
	"errors"
	"net/http"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

// ErrAccountProxyUnavailable 表示账号绑定了代理，但代理记录查询失败或不存在。
// 这是出口配置问题，不代表凭据失效：调用方不得改走直连，也不得据此冷却或停用账号。
var ErrAccountProxyUnavailable = infraerrors.New(
	http.StatusServiceUnavailable,
	"ACCOUNT_PROXY_UNAVAILABLE",
	"the proxy bound to this account cannot be resolved; the request was not sent",
)

// accountBoundProxyMissing 报告账号绑定了代理、但随账号加载的代理对象缺失或不是同一条。
// 只适用于从数据库完整加载的账号，调度元数据不带代理字段。
func accountBoundProxyMissing(account *Account) bool {
	return account != nil && account.ProxyID != nil &&
		(account.Proxy == nil || account.Proxy.ID != *account.ProxyID)
}

// WithVerifiedAccountProxy 返回使用 verified 代理的 latest。latest 来自调度缓存时，
// 缓存可能还没收到代理变更；缓存对象可能被并发请求共享，所以改浅拷贝。
func WithVerifiedAccountProxy(latest, verified *Account) *Account {
	if latest == nil || verified == nil || latest == verified {
		return latest
	}
	account := *latest
	account.ProxyID, account.Proxy = verified.ProxyID, verified.Proxy
	return &account
}

// requireAccountProxyURL 返回账号应使用的代理地址。未绑定代理时返回空字符串；
// 已绑定但无法解析时返回 ErrAccountProxyUnavailable，绝不以空地址代替。
//
// 优先使用随账号加载的代理对象，缺失或与 ProxyID 不一致时才补查一次。
// 账号刚从数据库完整加载时 proxyRepo 可传 nil：代理对象缺失即表示记录不存在。
// 已到期的代理仍照常返回：到期后是否改绑由 ResolveProxyFallbackTarget 决定。
func requireAccountProxyURL(ctx context.Context, account *Account, proxyRepo ProxyRepository) (string, error) {
	if account == nil || account.ProxyID == nil {
		return "", nil
	}
	if !accountBoundProxyMissing(account) {
		return account.Proxy.URL(), nil
	}
	if proxyRepo == nil {
		return "", ErrAccountProxyUnavailable.WithCause(errors.New("bound proxy is not loaded"))
	}
	proxy, err := proxyRepo.GetByID(ctx, *account.ProxyID)
	if err != nil {
		return "", ErrAccountProxyUnavailable.WithCause(err)
	}
	if proxy == nil {
		return "", ErrAccountProxyUnavailable.WithCause(ErrProxyNotFound)
	}
	return proxy.URL(), nil
}
