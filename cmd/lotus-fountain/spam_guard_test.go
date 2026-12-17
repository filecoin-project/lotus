package main

import (
	"context"
	"html/template"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	rice "github.com/GeertJohan/go.rice"

	"github.com/filecoin-project/go-address"
	"github.com/filecoin-project/go-state-types/crypto"

	"github.com/filecoin-project/lotus/api"
	"github.com/filecoin-project/lotus/api/v0api"
	"github.com/filecoin-project/lotus/build/buildconstants"
	"github.com/filecoin-project/lotus/chain/types"
)

func TestSpamGuarded(t *testing.T) {
	saved := buildconstants.BuildType
	t.Cleanup(func() { buildconstants.BuildType = saved })

	for _, tc := range []struct {
		name      string
		buildType int
		want      bool
	}{
		{"default (mainnet)", buildconstants.BuildDefault, true},
		{"mainnet", buildconstants.BuildMainnet, true},
		{"calibnet", buildconstants.BuildCalibnet, true},
		{"butterflynet", buildconstants.BuildButterflynet, false},
		{"2k", buildconstants.Build2k, false},
		{"debug", buildconstants.BuildDebug, false},
		{"interopnet", buildconstants.BuildInteropnet, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			buildconstants.BuildType = tc.buildType
			if got := spamGuarded(); got != tc.want {
				t.Fatalf("spamGuarded() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestFundsPageCaptchaMarkup(t *testing.T) {
	raw, err := os.ReadFile("site/funds.html")
	if err != nil {
		t.Fatal(err)
	}
	tmpl := template.Must(template.New("funds").Parse(string(raw)))

	render := func(siteKey string) string {
		var b strings.Builder
		if err := tmpl.Execute(&b, siteKey); err != nil {
			t.Fatal(err)
		}
		return b.String()
	}

	with := render("site-key")
	if !strings.Contains(with, "recaptcha/api.js") || !strings.Contains(with, `data-sitekey="site-key"`) {
		t.Fatal("with a site key the page should load reCAPTCHA")
	}

	without := render("")
	if strings.Contains(without, "recaptcha") {
		t.Fatal("without a site key the page should not reference reCAPTCHA")
	}
	if !strings.Contains(without, "<button type='submit'>Send Funds</button>") {
		t.Fatal("without a site key the page should have a plain submit button")
	}
}

// pushOnlyAPI counts the messages the faucet pushes; nothing else is called.
type pushOnlyAPI struct {
	v0api.FullNode
	pushed int
}

func (a *pushOnlyAPI) MpoolPushMessage(_ context.Context, msg *types.Message, _ *api.MessageSendSpec) (*types.SignedMessage, error) {
	a.pushed++
	return &types.SignedMessage{Message: *msg, Signature: crypto.Signature{Type: crypto.SigTypeBLS}}, nil
}

func TestUnguardedFaucetSkipsPerRequesterLimits(t *testing.T) {
	from, err := address.NewIDAddress(1000)
	if err != nil {
		t.Fatal(err)
	}
	fake := &pushOnlyAPI{}
	h := &handler{
		ctx:  context.Background(),
		api:  fake,
		from: from,
		// The second request would hit either requester limit if they were enforced.
		limiter: NewLimiter(LimiterConfig{
			TotalRate:   time.Millisecond,
			TotalBurst:  100,
			IPRate:      time.Hour,
			IPBurst:     1,
			WalletRate:  time.Hour,
			WalletBurst: 1,
		}),
		unguarded: true,
		box:       rice.MustFindBox("site"),
	}

	for i := 0; i < 3; i++ {
		req := httptest.NewRequest(http.MethodPost, "/send", strings.NewReader(url.Values{"address": {"t01001"}}.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.RemoteAddr = "192.0.2.1:1234"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("request %d: status %d, body %q", i+1, rec.Code, rec.Body.String())
		}
	}
	if fake.pushed != 3 {
		t.Fatalf("pushed %d messages, want 3", fake.pushed)
	}
}
