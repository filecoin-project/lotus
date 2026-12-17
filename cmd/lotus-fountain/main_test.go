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
