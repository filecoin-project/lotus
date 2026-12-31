package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/filecoin-project/lotus/api"
	"github.com/filecoin-project/lotus/api/v0api"
	"github.com/filecoin-project/lotus/chain/types"
	"github.com/filecoin-project/lotus/chain/types/mock"
)

func TestEmbeddedSite(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("RECAPTCHA_SITE_KEY", "test-site-key")
	t.Setenv("RECAPTCHA_SECRET_KEY", "test-secret")

	verify := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"success":true,"score":1}`))
	}))
	defer verify.Close()
	verifyURL, err := url.Parse(verify.URL)
	require.NoError(t, err)
	originalURL := VerifyURL
	t.Cleanup(func() { VerifyURL = originalURL })
	VerifyURL = verifyURL

	sent := &types.SignedMessage{Message: *mock.UnsignedMessage(mock.Address(100), mock.Address(101), 0)}
	node := &v0api.FullNodeStruct{}
	node.Internal.MpoolPushMessage = func(context.Context, *types.Message, *api.MessageSendSpec) (*types.SignedMessage, error) {
		return sent, nil
	}
	h := &handler{
		ctx:     t.Context(),
		api:     node,
		from:    sent.Message.From,
		limiter: NewLimiter(LimiterConfig{TotalBurst: 1, IPBurst: 1, WalletBurst: 1}),
	}
	routes, err := h.routes()
	require.NoError(t, err)

	check := func(req *http.Request, want string) {
		t.Helper()
		w := httptest.NewRecorder()
		routes.ServeHTTP(w, req)
		require.Equal(t, http.StatusOK, w.Code, "%s: %s", req.URL.Path, w.Body)
		require.Contains(t, w.Body.String(), want, "%s", req.URL.Path)
	}
	check(httptest.NewRequest(http.MethodGet, "/", nil), "funds.html")
	check(httptest.NewRequest(http.MethodGet, "/main.css", nil), "body {")
	check(httptest.NewRequest(http.MethodGet, "/funds.html", nil), `data-sitekey="test-site-key"`)

	req := httptest.NewRequest(http.MethodPost, "/send", strings.NewReader("address=t0101&g-recaptcha-response=test"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	check(req, sent.Cid().String())
}

func TestRemoteIP(t *testing.T) {
	for _, tc := range []struct {
		name       string
		remoteAddr string
		realIP     string
		want       string
	}{
		{
			name:       "public peer",
			remoteAddr: "203.0.113.5:40000",
			want:       "203.0.113.5",
		},
		{
			name:       "public peer claiming another address",
			remoteAddr: "203.0.113.5:40000",
			realIP:     "198.51.100.7",
			want:       "203.0.113.5",
		},
		{
			name:       "loopback proxy",
			remoteAddr: "127.0.0.1:40000",
			realIP:     "198.51.100.7",
			want:       "198.51.100.7",
		},
		{
			name:       "private network proxy",
			remoteAddr: "10.0.0.2:40000",
			realIP:     "198.51.100.7",
			want:       "198.51.100.7",
		},
		{
			name:       "proxy forwarding a value that is not an address",
			remoteAddr: "127.0.0.1:40000",
			realIP:     "198.51.100.7, 203.0.113.5",
			want:       "127.0.0.1",
		},
		{
			name:       "ipv4-mapped form of an address already limited",
			remoteAddr: "127.0.0.1:40000",
			realIP:     "::ffff:198.51.100.7",
			want:       "198.51.100.7",
		},
		{
			name:       "remote address without a port",
			remoteAddr: "203.0.113.5",
			realIP:     "198.51.100.7",
			want:       "203.0.113.5",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPost, "/send", nil)
			r.RemoteAddr = tc.remoteAddr
			if tc.realIP != "" {
				r.Header.Set("X-Real-IP", tc.realIP)
			}

			require.Equal(t, tc.want, remoteIP(r))
		})
	}
}
