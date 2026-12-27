//go:build unit

package handler

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

type proxyRecordingUpstream struct {
	*astraProCapturedUpstream
	proxies []string
}

func (u *proxyRecordingUpstream) Do(req *http.Request, proxyURL string, accountID int64, concurrency int) (*http.Response, error) {
	u.proxies = append(u.proxies, proxyURL)
	return u.astraProCapturedUpstream.Do(req, proxyURL, accountID, concurrency)
}

// The retry adopts the refreshed cache snapshot. A cache that has not seen a
// proxy edit must not move the request to the old proxy or a direct connection.
func TestResponsesRequestFilteredRetryKeepsVerifiedProxy(t *testing.T) {
	proxyID := int64(5)
	proxy := func(host string) *service.Proxy {
		return &service.Proxy{ID: proxyID, Protocol: "http", Host: host, Port: 8888, Status: service.StatusActive}
	}
	for name, stale := range map[string]*service.Proxy{"old address": proxy("old.invalid"), "not cached": nil} {
		t.Run(name, func(t *testing.T) {
			accounts := filteredAccounts(2)
			state := &filteredSnapshot{acquired: map[int64]int{}, released: map[int64]int{}, reads: map[int64]int{}}
			for i := range accounts {
				accounts[i].ProxyID, accounts[i].Proxy = &proxyID, proxy("new.invalid")
				cached := accounts[i]
				cached.Proxy = stale
				state.accounts = append(state.accounts, &cached)
			}
			f := &filteredFixture{snapshot: service.NewSchedulerSnapshotService(state, nil, &grokCredentialHandlerRepo{accounts: accounts}, nil, nil), slots: service.NewConcurrencyService(&filteredSlots{state: state})}
			upstream := &proxyRecordingUpstream{astraProCapturedUpstream: newAstraProCapturedUpstream(
				&http.Response{StatusCode: http.StatusBadRequest, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(filteredEnvelope))}, astra200())}
			h, _ := newRequestFilteredHandler(t, accounts, upstream, f)
			c, rec := newAstraProFailoverContext(t, `{"model":"gpt-5.1","input":"hello"}`)
			c.Request = c.Request.WithContext(profitSlotTestContext(t, h.gatewayService, 3132, false))
			h.Responses(c)
			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			require.Equal(t, []string{"http://new.invalid:8888", "http://new.invalid:8888"}, upstream.proxies)
		})
	}
}
