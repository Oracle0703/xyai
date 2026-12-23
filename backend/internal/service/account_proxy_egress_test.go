//go:build unit

package service

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/tlsfingerprint"
	"github.com/gin-gonic/gin"
	"github.com/imroc/req/v3"
	"github.com/stretchr/testify/require"
)

type egressProxyRepo struct {
	ProxyRepository
	proxy *Proxy
	err   error
	calls int
}

func (r *egressProxyRepo) GetByID(context.Context, int64) (*Proxy, error) {
	r.calls++
	return r.proxy, r.err
}

func egressProxy(id int64, host string) *Proxy {
	return &Proxy{ID: id, Protocol: "http", Host: host, Port: 8888, Status: StatusActive}
}

func egressAccount(proxyID *int64, proxy *Proxy) *Account {
	return &Account{
		ID: 99, Platform: PlatformOpenAI, Type: AccountTypeOAuth, Status: StatusActive, Schedulable: true, Concurrency: 2,
		ProxyID: proxyID, Proxy: proxy,
		Credentials: map[string]any{
			"access_token": "at", "refresh_token": "rt", "chatgpt_account_id": "acct",
			"expires_at": time.Now().Add(time.Hour).UTC().Format(time.RFC3339),
		},
	}
}

func TestRequireAccountProxyURL(t *testing.T) {
	id := int64(5)
	expiredAt := time.Now().Add(-time.Hour)
	expired := egressProxy(5, "expired.invalid")
	expired.Status, expired.ExpiresAt = StatusExpired, &expiredAt

	for _, tt := range []struct {
		name      string
		account   *Account
		repo      *egressProxyRepo
		want      string
		wantErr   bool
		wantCalls int
	}{
		{name: "nil account"},
		{name: "unbound", account: egressAccount(nil, nil), repo: &egressProxyRepo{err: errors.New("db down")}},
		{name: "loaded proxy needs no query", account: egressAccount(&id, egressProxy(5, "a.invalid")), repo: &egressProxyRepo{err: errors.New("db down")}, want: "http://a.invalid:8888"},
		{name: "expired proxy is still used", account: egressAccount(&id, expired), want: "http://expired.invalid:8888"},
		{name: "not loaded", account: egressAccount(&id, nil), repo: &egressProxyRepo{proxy: egressProxy(5, "b.invalid")}, want: "http://b.invalid:8888", wantCalls: 1},
		{name: "loaded proxy of another id", account: egressAccount(&id, egressProxy(4, "old.invalid")), repo: &egressProxyRepo{proxy: egressProxy(5, "b.invalid")}, want: "http://b.invalid:8888", wantCalls: 1},
		{name: "query failed", account: egressAccount(&id, nil), repo: &egressProxyRepo{err: errors.New("db down")}, wantErr: true, wantCalls: 1},
		{name: "record missing", account: egressAccount(&id, nil), repo: &egressProxyRepo{}, wantErr: true, wantCalls: 1},
		{name: "repository not configured", account: egressAccount(&id, nil), wantErr: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var repo ProxyRepository
			if tt.repo != nil {
				repo = tt.repo
			}
			got, err := requireAccountProxyURL(context.Background(), tt.account, repo)
			require.Equal(t, tt.want, got)
			require.Equal(t, tt.wantErr, errors.Is(err, ErrAccountProxyUnavailable))
			require.Equal(t, tt.wantErr, err != nil)
			if tt.repo != nil {
				require.Equal(t, tt.wantCalls, tt.repo.calls)
			}
		})
	}
}

func TestOpenAIRefreshAccountToken_ProxyUnavailableSendsNothing(t *testing.T) {
	id := int64(5)
	client := &openaiOAuthClientRefreshStub{}
	repo := &egressProxyRepo{err: errors.New("db down")}
	svc := NewOpenAIOAuthService(repo, client)
	defer svc.Stop()

	_, err := svc.RefreshAccountToken(context.Background(), egressAccount(&id, nil))
	require.ErrorIs(t, err, ErrAccountProxyUnavailable)
	require.Zero(t, client.refreshCalls)

	// 对照：代理已随账号加载时照常刷新，不受查询故障影响。
	_, err = svc.RefreshAccountToken(context.Background(), egressAccount(&id, egressProxy(5, "a.invalid")))
	require.NotErrorIs(t, err, ErrAccountProxyUnavailable)
	require.EqualValues(t, 1, client.refreshCalls)
	require.Equal(t, 1, repo.calls)
}

// 代理无法解析时只跳过本轮：不重试、不冷却、不标记错误，也不触发平台熔断。
func TestTokenRefreshService_ProxyUnavailableSkipsCycleWithoutPenalty(t *testing.T) {
	repo := &tokenRefreshAccountRepo{}
	cfg := &config.Config{TokenRefresh: config.TokenRefreshConfig{MaxRetries: 3, ProviderFailureThreshold: 1}}
	svc := NewTokenRefreshService(repo, nil, nil, nil, nil, &tokenCacheInvalidatorStub{}, nil, cfg, nil)
	account := egressAccount(nil, nil)

	refresher := &tokenRefresherStub{err: ErrAccountProxyUnavailable.WithCause(errors.New("db down"))}
	err := svc.refreshWithRetry(context.Background(), account, refresher, refresher, time.Hour)
	require.ErrorIs(t, err, errRefreshSkipped)
	require.Zero(t, repo.setTempUnschedCalls)
	require.Zero(t, repo.setErrorCalls)
	state := &tokenRefreshProviderState{service: svc}
	state.recordResult(err)
	require.False(t, state.isTripped())

	// 对照：普通刷新失败仍按原规则冷却。
	refresher = &tokenRefresherStub{err: errors.New("upstream 502")}
	err = svc.refreshWithRetry(context.Background(), account, refresher, refresher, time.Hour)
	require.Error(t, err)
	require.Equal(t, 1, repo.setTempUnschedCalls)
}

func TestOpenAIPrivacy_ProxyUnavailableSendsNothing(t *testing.T) {
	id := int64(5)
	broken := &egressProxyRepo{err: errors.New("db down")}
	for name, run := range map[string]func(PrivacyClientFactory, ProxyRepository, *tokenRefreshAccountRepo, *Account){
		"background": func(f PrivacyClientFactory, p ProxyRepository, r *tokenRefreshAccountRepo, a *Account) {
			(&TokenRefreshService{accountRepo: r, proxyRepo: p, privacyClientFactory: f}).ensureOpenAIPrivacy(context.Background(), a)
		},
		"admin ensure": func(f PrivacyClientFactory, p ProxyRepository, r *tokenRefreshAccountRepo, a *Account) {
			(&adminServiceImpl{accountRepo: r, proxyRepo: p, privacyClientFactory: f}).EnsureOpenAIPrivacy(context.Background(), a)
		},
		"admin force": func(f PrivacyClientFactory, p ProxyRepository, r *tokenRefreshAccountRepo, a *Account) {
			(&adminServiceImpl{accountRepo: r, proxyRepo: p, privacyClientFactory: f}).ForceOpenAIPrivacy(context.Background(), a)
		},
	} {
		t.Run(name, func(t *testing.T) {
			var proxies []string
			factory := func(proxyURL string) (*req.Client, error) {
				proxies = append(proxies, proxyURL)
				return nil, errors.New("stop before request")
			}
			repo := &tokenRefreshAccountRepo{}
			run(factory, broken, repo, egressAccount(&id, nil))
			require.Empty(t, proxies)
			require.Zero(t, repo.updateExtraCalls, "must not record a privacy state")

			run(factory, broken, repo, egressAccount(&id, egressProxy(5, "a.invalid")))
			require.Equal(t, []string{"http://a.invalid:8888"}, proxies)
		})
	}
}

func TestOpenAIQuotaService_ProxyUnavailableSendsNothing(t *testing.T) {
	id := int64(5)
	account := egressAccount(&id, nil)
	repo := &tokenRefreshAccountRepo{}
	repo.accountsByID = map[int64]*Account{account.ID: account}
	clients := 0
	svc := NewOpenAIQuotaService(repo, &egressProxyRepo{err: errors.New("db down")}, NewOpenAITokenProvider(repo, nil, nil),
		func(string) (*req.Client, error) { clients++; return nil, errors.New("stop before request") }, nil)

	_, err := svc.QueryUsage(context.Background(), account.ID)
	require.ErrorIs(t, err, ErrAccountProxyUnavailable)
	require.Zero(t, clients)
}

// 绑定的代理记录缺失时，默认与高级调度器都应改选其他账号，而不是用空代理直连。
func TestOpenAIScheduling_SkipsAccountWhoseBoundProxyIsMissing(t *testing.T) {
	groupID, proxyID := int64(10103), int64(5)
	for _, advanced := range []string{"", "true"} {
		for _, sticky := range []bool{false, true} {
			broken := Account{ID: 1, Platform: PlatformOpenAI, Type: AccountTypeOAuth, Status: StatusActive, Schedulable: true, Concurrency: 1, Priority: 0, GroupIDs: []int64{groupID}, ProxyID: &proxyID}
			healthy := broken
			healthy.ID, healthy.Priority, healthy.Proxy = 2, 5, egressProxy(proxyID, "a.invalid")
			gatewayCache := &schedulerTestGatewayCache{sessionBindings: map[string]int64{}}
			if sticky {
				gatewayCache.sessionBindings["openai:s1"] = broken.ID
			}
			svc := &OpenAIGatewayService{
				accountRepo:      schedulerTestOpenAIAccountRepo{accounts: []Account{broken, healthy}},
				cache:            gatewayCache,
				cfg:              &config.Config{},
				rateLimitService: newOpenAIAdvancedSchedulerRateLimitService(advanced),
				schedulerSnapshot: &SchedulerSnapshotService{cache: &openAISnapshotCacheStub{
					snapshotAccounts: []*Account{&broken, &healthy},
					accountsByID:     map[int64]*Account{1: &broken, 2: &healthy},
				}},
				concurrencyService: NewConcurrencyService(schedulerTestConcurrencyCache{}),
			}
			selection, _, err := svc.SelectAccountWithScheduler(context.Background(), &groupID, "", "s1", "gpt-5.1", nil, OpenAIUpstreamTransportAny, false)
			require.NoError(t, err, "advanced=%q sticky=%v", advanced, sticky)
			require.Equal(t, healthy.ID, selection.Account.ID, "advanced=%q sticky=%v", advanced, sticky)
		}
	}
}

func egressAcquire(t *testing.T, pool *openAIWSConnPool, mutate func(*openAIWSAcquireRequest)) (*openAIWSConnLease, error) {
	t.Helper()
	r := openAIWSAcquireRequest{Account: egressAccount(nil, nil), WSURL: "wss://example.invalid/v1/responses"}
	mutate(&r)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	return pool.Acquire(ctx, r)
}

func newEgressPool(t *testing.T, maxConns int) *openAIWSConnPool {
	t.Helper()
	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.MaxConnsPerAccount = maxConns
	cfg.Gateway.OpenAIWS.MaxIdlePerAccount = maxConns
	pool := newOpenAIWSConnPool(cfg)
	pool.setClientDialerForTest(&openAIWSFakeDialer{})
	t.Cleanup(pool.Close)
	return pool
}

func TestOpenAIWSConnPool_NeverReusesConnAcrossEgress(t *testing.T) {
	const a, b = "http://u:p1@a.invalid:8888", "http://u:p1@b.invalid:8888"
	for _, tt := range []struct{ name, from, to string }{
		{"address changed", a, b},
		{"credential changed", a, "http://u:p2@a.invalid:8888"},
		{"proxy to direct", a, ""},
		{"direct to proxy", "", a},
	} {
		// 容量为 1 时必须淘汰旧出口的空闲连接再新建，不能复用，也不能一直等待。
		for _, maxConns := range []int{1, 4} {
			t.Run(tt.name, func(t *testing.T) {
				pool := newEgressPool(t, maxConns)
				first, err := egressAcquire(t, pool, func(r *openAIWSAcquireRequest) { r.ProxyURL = tt.from })
				require.NoError(t, err)
				oldID := first.ConnID()
				first.Release()

				same, err := egressAcquire(t, pool, func(r *openAIWSAcquireRequest) { r.ProxyURL = " " + tt.from + " " })
				require.NoError(t, err)
				require.Equal(t, oldID, same.ConnID(), "same egress must still reuse")
				same.Release()

				_, err = egressAcquire(t, pool, func(r *openAIWSAcquireRequest) {
					r.ProxyURL, r.PreferredConnID, r.ForcePreferredConn = tt.to, oldID, true
				})
				require.ErrorIs(t, err, errOpenAIWSPreferredConnUnavailable)

				next, err := egressAcquire(t, pool, func(r *openAIWSAcquireRequest) { r.ProxyURL, r.PreferredConnID = tt.to, oldID })
				require.NoError(t, err)
				require.NotEqual(t, oldID, next.ConnID())
				next.Release()
			})
		}
	}
}

// 容量被旧出口的在途连接占满时，新出口请求等它释放后新建连接，而不是排队复用它。
func TestOpenAIWSConnPool_WaiterOnNewEgressDialsAfterOldConnReleases(t *testing.T) {
	pool := newEgressPool(t, 1)
	old, err := egressAcquire(t, pool, func(r *openAIWSAcquireRequest) { r.ProxyURL = "http://a.invalid:8888" })
	require.NoError(t, err)

	type outcome struct {
		lease *openAIWSConnLease
		err   error
	}
	done := make(chan outcome, 1)
	go func() {
		lease, err := pool.Acquire(context.Background(), openAIWSAcquireRequest{
			Account: egressAccount(nil, nil), WSURL: "wss://example.invalid/v1/responses", ProxyURL: "http://b.invalid:8888",
		})
		done <- outcome{lease, err}
	}()
	select {
	case <-done:
		t.Fatal("acquired while the only slot is held by the old egress")
	case <-time.After(50 * time.Millisecond):
	}
	old.Release()
	select {
	case got := <-done:
		require.NoError(t, got.err)
		require.NotEqual(t, old.ConnID(), got.lease.ConnID())
		got.lease.Release()
	case <-time.After(2 * time.Second):
		t.Fatal("waiter was not woken after the old connection was released")
	}
}

// egressUpstream 记录是否有请求发往上游。
type egressUpstream struct{ calls int }

func (u *egressUpstream) Do(*http.Request, string, int64, int) (*http.Response, error) {
	u.calls++
	return nil, errors.New("unexpected upstream request")
}

func (u *egressUpstream) DoWithTLS(req *http.Request, proxyURL string, accountID int64, concurrency int, _ *tlsfingerprint.Profile) (*http.Response, error) {
	return u.Do(req, proxyURL, accountID, concurrency)
}

type egressAccountRepo struct {
	AccountRepository
	account *Account
}

func (r *egressAccountRepo) GetByID(context.Context, int64) (*Account, error) { return r.account, nil }

// 账号级旁路请求（探测、测试、模型列表、余额）在代理记录缺失时同样不得直连。
func TestAccountSideRequests_BoundProxyMissingSendsNothing(t *testing.T) {
	gin.SetMode(gin.TestMode)
	id := int64(5)
	ctx := context.Background()
	kimi := func(credentials map[string]any) *Account {
		account := egressAccount(&id, nil)
		account.Platform, account.Type, account.Credentials = PlatformKimi, AccountTypeAPIKey, credentials
		return account
	}

	for name, call := range map[string]func(*egressUpstream) error{
		"usage probe": func(*egressUpstream) error {
			_, err := (&AccountUsageService{}).probeOpenAICodexSnapshot(ctx, egressAccount(&id, nil))
			return err
		},
		"codex models": func(up *egressUpstream) error {
			_, err := (&OpenAIGatewayService{httpUpstream: up}).FetchCodexModelsManifest(ctx, egressAccount(&id, nil), "", "")
			return err
		},
		"upstream models": func(up *egressUpstream) error {
			req := httptest.NewRequest(http.MethodGet, "https://api.invalid/v1/models", nil)
			resp, err := (&AccountTestService{httpUpstream: up}).doUpstreamModelsRequest(req, "", egressAccount(&id, nil))
			if resp != nil {
				_ = resp.Body.Close()
			}
			return err
		},
		"agent identity task": func(*egressUpstream) error {
			_, privateKey := newTestAgentIdentityKey(t)
			account := egressAccount(&id, nil)
			account.Credentials = map[string]any{
				"auth_mode": OpenAIAuthModeAgentIdentity, "agent_runtime_id": "runtime", "agent_private_key": privateKey,
			}
			_, err := registerAgentIdentityTask(ctx, account)
			return err
		},
		"cn balance": func(up *egressUpstream) error {
			svc := NewCNProviderBalanceService(nil, &egressProxyRepo{err: errors.New("db down")}, up, &config.Config{})
			_, err := svc.queryBalanceForAccount(ctx, kimi(map[string]any{"api_key": "k"}))
			return err
		},
		"plugin identity": func(up *egressUpstream) error {
			svc := &OpenAIGatewayService{httpUpstream: up, accountRepo: &egressAccountRepo{account: egressAccount(&id, nil)}}
			_, err := svc.ResolvePluginOutboundIdentity(ctx, newPluginAccountScope(pluginAccountScopeEntry{Platform: PlatformOpenAI}), 99)
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			upstream := &egressUpstream{}
			require.ErrorIs(t, call(upstream), ErrAccountProxyUnavailable)
			require.Zero(t, upstream.calls)
		})
	}

	t.Run("connection test", func(t *testing.T) {
		upstream := &egressUpstream{}
		recorder := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(recorder)
		c.Request = httptest.NewRequest(http.MethodPost, "/", nil)
		svc := &AccountTestService{accountRepo: &egressAccountRepo{account: egressAccount(&id, nil)}, httpUpstream: upstream}
		require.Error(t, svc.TestAccountConnection(c, 99, "", "", ""))
		require.Zero(t, upstream.calls)
		require.Contains(t, recorder.Body.String(), ErrAccountProxyUnavailable.Message)
	})

	t.Run("iq probe", func(t *testing.T) {
		upstream := &egressUpstream{}
		prober := &gptIQUpstreamProber{tests: &AccountTestService{httpUpstream: upstream}, tokens: &gptIQStaticToken{token: "t"}, now: time.Now}
		result := prober.Probe(ctx, egressAccount(&id, nil), GPTIQProbeRequest{Model: "gpt-6"})
		require.Equal(t, GPTQuotaStatusAccountUnavailable, result.Reason)
		require.False(t, result.Dispatched)
		require.Zero(t, upstream.calls)
	})
}

// 调度缓存可能还没收到代理变更：无论缓存里是什么，交给转发层的都必须是数据库里的代理。
func TestOpenAIScheduling_StaleCacheNeverOverridesVerifiedProxy(t *testing.T) {
	gid, bound, previous := int64(10103), int64(5), int64(6)
	account := func(proxyID *int64, proxy *Proxy) *Account {
		a := egressAccount(proxyID, proxy)
		a.GroupIDs = []int64{gid}
		return a
	}
	for name, cached := range map[string]*Account{
		"address edited in place": account(&bound, egressProxy(5, "old.invalid")),
		"rebound to another id":   account(&previous, egressProxy(6, "old.invalid")),
		"bound after caching":     account(nil, nil),
		"cached without proxy":    account(&bound, nil),
	} {
		for _, advanced := range []string{"", "true"} {
			for _, batch := range []bool{false, true} {
				for _, sticky := range []bool{false, true} {
					t.Run(fmt.Sprintf("%s/advanced=%s/batch=%t/sticky=%t", name, advanced, batch, sticky), func(t *testing.T) {
						cfg := &config.Config{}
						cfg.Gateway.Scheduling.LoadBatchEnabled = batch
						bindings := map[string]int64{}
						if sticky {
							bindings["openai:s1"] = cached.ID
						}
						repo := schedulerTestOpenAIAccountRepo{accounts: []Account{*account(&bound, egressProxy(5, "new.invalid"))}}
						svc := &OpenAIGatewayService{
							accountRepo:      repo,
							cache:            &schedulerTestGatewayCache{sessionBindings: bindings},
							cfg:              cfg,
							rateLimitService: newOpenAIAdvancedSchedulerRateLimitService(advanced),
							schedulerSnapshot: &SchedulerSnapshotService{accountRepo: repo, cache: &openAISnapshotCacheStub{
								snapshotAccounts: []*Account{cached}, accountsByID: map[int64]*Account{cached.ID: cached},
							}},
							concurrencyService: NewConcurrencyService(schedulerTestConcurrencyCache{}),
						}
						before := *cached
						selection, _, err := svc.SelectAccountWithScheduler(context.Background(), &gid, "", "s1", "gpt-5.1", nil, OpenAIUpstreamTransportAny, false)
						require.NoError(t, err)
						require.Equal(t, bound, *selection.Account.ProxyID)
						require.Equal(t, "http://new.invalid:8888", selection.Account.Proxy.URL())
						require.Equal(t, before.ProxyID, cached.ProxyID, "shared cache entry must not be mutated")
						require.Equal(t, before.Proxy, cached.Proxy, "shared cache entry must not be mutated")
					})
				}
			}
		}
	}
}

// egressRotatingRepo 每次读库都返回更新的代理地址，用来判断最终采用的是哪一次读取。
type egressRotatingRepo struct {
	schedulerTestOpenAIAccountRepo
	reads *int
}

func (r egressRotatingRepo) GetByID(ctx context.Context, id int64) (*Account, error) {
	account, err := r.schedulerTestOpenAIAccountRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	*r.reads++
	latest := *account
	latest.Proxy = egressProxy(*account.ProxyID, fmt.Sprintf("read-%d.invalid", *r.reads))
	return &latest, nil
}

// 缓存不可用而重新读库时，后一次读到的代理更新，不得再被前一次复核结果覆盖。
func TestOpenAIScheduling_LaterDatabaseReadIsNotOverridden(t *testing.T) {
	gid, bound := int64(10103), int64(5)
	stored := egressAccount(&bound, egressProxy(5, "stored.invalid"))
	stored.GroupIDs = []int64{gid}
	incomplete := *stored
	incomplete.Proxy = nil
	for name, byID := range map[string]map[int64]*Account{
		"cache miss":           {},
		"cached without proxy": {stored.ID: &incomplete},
	} {
		for _, batch := range []bool{false, true} {
			for _, sticky := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/batch=%t/sticky=%t", name, batch, sticky), func(t *testing.T) {
					cfg := &config.Config{}
					cfg.Gateway.Scheduling.LoadBatchEnabled = batch
					cfg.Gateway.Scheduling.DbFallbackEnabled = true
					bindings := map[string]int64{}
					if sticky {
						bindings["openai:s1"] = stored.ID
					}
					reads := 0
					repo := egressRotatingRepo{schedulerTestOpenAIAccountRepo{accounts: []Account{*stored}}, &reads}
					svc := &OpenAIGatewayService{
						accountRepo:      repo,
						cache:            &schedulerTestGatewayCache{sessionBindings: bindings},
						cfg:              cfg,
						rateLimitService: newOpenAIAdvancedSchedulerRateLimitService(""),
						schedulerSnapshot: &SchedulerSnapshotService{accountRepo: repo, cfg: cfg, cache: &openAISnapshotCacheStub{
							snapshotAccounts: []*Account{stored}, accountsByID: byID,
						}},
						concurrencyService: NewConcurrencyService(schedulerTestConcurrencyCache{}),
					}
					selection, _, err := svc.SelectAccountWithScheduler(context.Background(), &gid, "", "s1", "gpt-5.1", nil, OpenAIUpstreamTransportAny, false)
					require.NoError(t, err)
					require.Greater(t, reads, 1)
					require.Equal(t, fmt.Sprintf("http://read-%d.invalid:8888", reads), selection.Account.Proxy.URL())
				})
			}
		}
	}
}

// 所有平台共用的出口检查：缓存条目缺代理时回源一次，仍缺失则拒绝，不得交给转发层直连。
func TestSchedulerHydration_NeverReturnsAccountWithMissingProxy(t *testing.T) {
	id := int64(5)
	cached := egressAccount(&id, nil)
	cached.Platform = PlatformKimi
	hydrate := func(stored *Account) (*Account, error) {
		svc := &SchedulerSnapshotService{
			cache:       &openAISnapshotCacheStub{accountsByID: map[int64]*Account{cached.ID: cached}},
			accountRepo: &egressAccountRepo{account: stored},
		}
		return svc.hydrateSelectedAccount(context.Background(), nil, cached)
	}

	got, err := hydrate(egressAccount(&id, egressProxy(5, "a.invalid")))
	require.NoError(t, err)
	require.Equal(t, "http://a.invalid:8888", got.Proxy.URL())

	got, err = hydrate(egressAccount(&id, nil))
	require.ErrorIs(t, err, ErrAccountProxyUnavailable)
	require.Nil(t, got)
}
