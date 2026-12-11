package drand

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	dchain "github.com/drand/drand/v2/common/chain"
	hclient "github.com/drand/go-clients/client/http"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/filecoin-project/go-state-types/network"

	"github.com/filecoin-project/lotus/build/buildconstants"
)

func TestPrintGroupInfo(t *testing.T) {
	server := buildconstants.DrandConfigs[buildconstants.DrandTestnet].Servers[0]
	chainInfo := buildconstants.DrandConfigs[buildconstants.DrandTestnet].ChainInfoJSON

	drandChain, err := dchain.InfoFromJSON(bytes.NewReader([]byte(chainInfo)))
	assert.NoError(t, err)
	c, err := hclient.NewWithInfo(&logger{&log.SugaredLogger, "drand"}, server, drandChain, nil)

	assert.NoError(t, err)
	chain, err := c.FetchChainInfo(context.Background(), nil)
	assert.NoError(t, err)
	err = chain.ToJSON(os.Stdout, nil)
	assert.NoError(t, err)
}

func TestMaxBeaconRoundForEpoch(t *testing.T) {
	todayTs := uint64(1652222222)
	db, err := NewDrandBeacon(todayTs, buildconstants.BlockDelaySecs, nil, buildconstants.DrandConfigs[buildconstants.DrandTestnet])
	assert.NoError(t, err)
	assert.True(t, db.IsChained())
	mbr15 := db.MaxBeaconRoundForEpoch(network.Version15, 100)
	mbr16 := db.MaxBeaconRoundForEpoch(network.Version16, 100)
	assert.Equal(t, mbr15+1, mbr16)
}

func TestQuicknetIsChained(t *testing.T) {
	todayTs := uint64(1652222222)
	db, err := NewDrandBeacon(todayTs, buildconstants.BlockDelaySecs, nil, buildconstants.DrandConfigs[buildconstants.DrandQuicknet])
	assert.NoError(t, err)
	assert.False(t, db.IsChained())
}

func TestCloseCancelsDrandEntry(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

	requestStarted := make(chan struct{}, 1)
	requestCanceled := make(chan struct{}, 1)
	relay := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/public/2") {
			http.NotFound(w, r)
			return
		}
		requestStarted <- struct{}{}
		select {
		case <-r.Context().Done():
			requestCanceled <- struct{}{}
		case <-ctx.Done():
		}
	}))
	defer relay.Close()
	defer cancel()

	config := buildconstants.DrandConfigs[buildconstants.DrandQuicknet]
	config.Servers = []string{relay.URL}
	db, err := NewDrandBeacon(uint64(time.Now().Unix()), buildconstants.BlockDelaySecs, nil, config)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.Close()) })

	responses := db.Entry(ctx, 2)
	select {
	case <-requestStarted:
	case <-ctx.Done():
		t.Fatal("timed out waiting for drand request")
	}

	require.NoError(t, db.Close())
	select {
	case <-requestCanceled:
	case <-ctx.Done():
		t.Fatal("timed out waiting for drand request cancellation")
	}
	select {
	case response := <-responses:
		require.Error(t, response.Err)
	case <-ctx.Done():
		t.Fatal("timed out waiting for beacon response")
	}
	require.NoError(t, db.Close())
	require.ErrorIs(t, (<-db.Entry(ctx, 2)).Err, errBeaconClosed)
}
