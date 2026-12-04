package paych

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"sort"

	"github.com/ipfs/go-cid"
	"github.com/ipfs/go-datastore"
	"github.com/ipfs/go-datastore/query"

	"github.com/filecoin-project/go-address"
	"github.com/filecoin-project/go-state-types/actors"

	"github.com/filecoin-project/lotus/api/v1api"
	"github.com/filecoin-project/lotus/chain/actors/builtin/paych"
	"github.com/filecoin-project/lotus/chain/types"
	"github.com/filecoin-project/lotus/cmd/lotus-shed/shedgen"
)

// Export lists stored channels when channel is undefined, or exports that channel's vouchers.
func Export(ctx context.Context, metadata datastore.Read, channel address.Address, out io.Writer) error {
	// The manager used this address for records whose channel creation was pending.
	pending, err := address.NewActorAddress([]byte("empty"))
	if err != nil {
		return err
	}
	records, err := metadata.Query(ctx, query.Query{Prefix: "/paych/ChannelInfo"})
	if err != nil {
		return err
	}
	defer records.Close() //nolint:errcheck

	for item := range records.Next() {
		if item.Error != nil {
			return item.Error
		}
		var record shedgen.PaychChannelInfo
		if err := record.UnmarshalCBOR(bytes.NewReader(item.Value)); err != nil {
			return fmt.Errorf("reading %s: %w", item.Key, err)
		}
		if record.Channel == nil || *record.Channel == pending {
			continue
		}
		if channel == address.Undef {
			if _, err := fmt.Fprintln(out, *record.Channel); err != nil {
				return err
			}
			continue
		}
		if *record.Channel == channel {
			return writeVouchers(out, record.Vouchers)
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if channel != address.Undef {
		return fmt.Errorf("channel %s is not in the local payment channel records", channel)
	}
	return nil
}

func writeVouchers(out io.Writer, vouchers []*shedgen.PaychVoucherInfo) error {
	for _, entry := range vouchers {
		if entry == nil || entry.Voucher == nil {
			return fmt.Errorf("missing signed voucher in payment channel record")
		}
	}
	sort.Slice(vouchers, func(i, j int) bool {
		a, b := vouchers[i].Voucher, vouchers[j].Voucher
		if a.Lane == b.Lane {
			return a.Nonce < b.Nonce
		}
		return a.Lane < b.Lane
	})
	for _, entry := range vouchers {
		v := entry.Voucher
		var buf bytes.Buffer
		if err := v.MarshalCBOR(&buf); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(out, "Lane %d, Nonce %d: %s; %s\n", v.Lane, v.Nonce, types.FIL(v.Amount), base64.RawURLEncoding.EncodeToString(buf.Bytes())); err != nil {
			return err
		}
	}
	return nil
}

// Redeem sends the signed voucher to its channel from the counterparty's wallet.
func Redeem(ctx context.Context, node v1api.FullNode, from address.Address, voucher string, secret []byte) (cid.Cid, error) {
	sv, err := paych.DecodeSignedVoucher(voucher)
	if err != nil {
		return cid.Undef, fmt.Errorf("decoding signed voucher: %w", err)
	}
	nv, err := node.StateNetworkVersion(ctx, types.EmptyTSK)
	if err != nil {
		return cid.Undef, err
	}
	av, err := actors.VersionForNetwork(nv)
	if err != nil {
		return cid.Undef, err
	}
	msg, err := paych.Message(av, from).Update(sv.ChannelAddr, sv, secret)
	if err != nil {
		return cid.Undef, err
	}
	signed, err := node.MpoolPushMessage(ctx, msg, nil)
	if err != nil {
		return cid.Undef, err
	}
	return signed.Cid(), nil
}
