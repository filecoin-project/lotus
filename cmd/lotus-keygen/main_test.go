package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/filecoin-project/lotus/chain/types"
	"github.com/filecoin-project/lotus/chain/wallet"
)

func TestWriteKeyFilePermissions(t *testing.T) {
	ctx := context.Background()

	w, err := wallet.NewWallet(wallet.NewMemKeyStore())
	require.NoError(t, err)

	addr, err := w.WalletNew(ctx, types.KTSecp256k1)
	require.NoError(t, err)

	ki, err := w.WalletExport(ctx, addr)
	require.NoError(t, err)

	path := filepath.Join(t.TempDir(), addr.String()+".key")
	require.NoError(t, writeKeyFile(path, ki))

	st, err := os.Stat(path)
	require.NoError(t, err)

	perm := st.Mode().Perm()
	// The same bits node/repo/fsrepo.go refuses to load a keystore entry with.
	require.Zero(t, perm&0077, "key file mode %#o is readable beyond its owner", perm)

	b, err := os.ReadFile(path)
	require.NoError(t, err)

	var got types.KeyInfo
	require.NoError(t, json.Unmarshal(b, &got))
	require.Equal(t, *ki, got)
}
