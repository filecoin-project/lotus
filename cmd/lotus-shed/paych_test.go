package main

import (
	"bytes"
	"encoding/base64"
	"testing"

	"github.com/ipfs/go-datastore"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v2"

	"github.com/filecoin-project/go-address"

	"github.com/filecoin-project/lotus/node/repo"
)

// Vouchers marked as submitted by the old manager must still be exportable.
func TestExportLegacyVoucher(t *testing.T) {
	const record = "rmZBbW91bnRAZlRhcmdldEMA0wlnQ2hhbm5lbEMA0glnQ29udHJvbEMA1AloTmV4dExhbmUAaFNldHRsaW5n9GhWb3VjaGVyc4GjZVByb29mQGdWb3VjaGVyi0MA0gkAAED2AwlJAA3gtrOnZAAAAIBEAQECA2lTdWJtaXR0ZWT1aUNoYW5uZWxJRHgkMDAwMDAwMDAtMTExMS0yMjIyLTMzMzMtNDQ0NDQ0NDQ0NDQ0aUNyZWF0ZU1zZ/ZpRGlyZWN0aW9uAWtBZGRGdW5kc01zZ/ZtUGVuZGluZ0Ftb3VudEBvQXZhaWxhYmxlQW1vdW50QHZQZW5kaW5nQXZhaWxhYmxlQW1vdW50QA"
	data, err := base64.RawStdEncoding.DecodeString(record)
	require.NoError(t, err)
	dir := t.TempDir()
	r, err := repo.NewFS(dir)
	require.NoError(t, err)
	require.NoError(t, r.Init(repo.FullNode))
	lr, err := r.Lock(repo.FullNode)
	require.NoError(t, err)
	ds, err := lr.Datastore(t.Context(), "/metadata")
	require.NoError(t, err)
	require.NoError(t, ds.Put(t.Context(), datastore.NewKey("/paych/ChannelInfo/00000000-1111-2222-3333-444444444444"), data))
	require.NoError(t, lr.Close())
	channel, err := address.NewIDAddress(1234)
	require.NoError(t, err)

	var out bytes.Buffer
	app := cli.NewApp()
	app.Commands = []*cli.Command{paychCmd}
	app.Flags = []cli.Flag{&cli.StringFlag{Name: "repo", Value: dir}}
	app.Writer = &out
	require.NoError(t, app.RunContext(t.Context(), []string{"lotus-shed", "paych", "list"}))
	require.Equal(t, channel.String()+"\n", out.String())

	out.Reset()
	require.NoError(t, app.RunContext(t.Context(), []string{"lotus-shed", "paych", "export", channel.String()}))
	require.Equal(t, "Lane 3, Nonce 9: 1 FIL; i0MA0gkAAED2AwlJAA3gtrOnZAAAAIBEAQECAw\n", out.String())
}
