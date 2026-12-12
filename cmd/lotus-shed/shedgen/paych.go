package shedgen

import (
	"github.com/filecoin-project/go-address"
	paychtypes "github.com/filecoin-project/go-state-types/builtin/v8/paych"
)

// PaychChannelInfo reads the fields needed for voucher recovery from the manager's CBOR maps.
type PaychChannelInfo struct {
	Channel  *address.Address
	Vouchers []*PaychVoucherInfo
}

type PaychVoucherInfo struct {
	Voucher *paychtypes.SignedVoucher
}
