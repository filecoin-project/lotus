package types

import (
	"bytes"
	"errors"
	"fmt"

	"github.com/ipfs/go-cid"
	cbg "github.com/whyrusleeping/cbor-gen"

	"github.com/filecoin-project/go-address"
)

var ErrActorNotFound = errors.New("actor not found")

// ActorV4 is Actor State for state tree version up to 4
type ActorV4 struct {
	// Identifies the type of actor (string coded as a CID), see `chain/actors/actors.go`.
	Code    cid.Cid
	Head    cid.Cid
	Nonce   uint64
	Balance BigInt
}

// ActorV5 is Actor State for state tree version 5
type ActorV5 struct {
	// Identifies the type of actor (string coded as a CID), see `chain/actors/actors.go`.
	Code    cid.Cid
	Head    cid.Cid
	Nonce   uint64
	Balance BigInt
	// The f4 address of the actor, if any.
	DelegatedAddress *address.Address
}

// ActorV6 is the on-chain actor record for state tree version 6.
type ActorV6 struct {
	Type    string
	Head    cid.Cid
	Nonce   uint64
	Balance BigInt
	// The f4 address of the actor, if any.
	DelegatedAddress *address.Address
}

func AsActorV4(a *ActorV5) *ActorV4 {
	return &ActorV4{
		Code:    a.Code,
		Head:    a.Head,
		Nonce:   a.Nonce,
		Balance: a.Balance,
	}
}

func AsActorV5(a *ActorV4) *ActorV5 {
	return &ActorV5{
		Code:    a.Code,
		Head:    a.Head,
		Nonce:   a.Nonce,
		Balance: a.Balance,
	}
}

func AsActorFromV5(a *ActorV5, actorType string) *Actor {
	return &Actor{
		Code:             a.Code,
		Head:             a.Head,
		Nonce:            a.Nonce,
		Balance:          a.Balance,
		DelegatedAddress: a.DelegatedAddress,
		Type:             actorType,
	}
}

func AsActorFromV6(a *ActorV6, code cid.Cid) *Actor {
	return &Actor{
		Code:             code,
		Head:             a.Head,
		Nonce:            a.Nonce,
		Balance:          a.Balance,
		DelegatedAddress: a.DelegatedAddress,
		Type:             a.Type,
	}
}

// Actor is the public view of an actor, with its resolved code CID and type name when known.
type Actor struct {
	Code    cid.Cid
	Head    cid.Cid
	Nonce   uint64
	Balance BigInt
	// The f4 address of the actor, if any.
	DelegatedAddress *address.Address
	// The actor's manifest name, or empty when unknown.
	Type string
}

func (a *Actor) Tov4() *ActorV4 {
	return &ActorV4{
		Code:    a.Code,
		Head:    a.Head,
		Nonce:   a.Nonce,
		Balance: a.Balance,
	}
}

func (a *Actor) Tov5() *ActorV5 {
	return &ActorV5{
		Code:             a.Code,
		Head:             a.Head,
		Nonce:            a.Nonce,
		Balance:          a.Balance,
		DelegatedAddress: a.DelegatedAddress,
	}
}

// Tov6 takes the type name resolved from the destination state tree's manifest.
func (a *Actor) Tov6(actorType string) *ActorV6 {
	return &ActorV6{
		Type:             actorType,
		Head:             a.Head,
		Nonce:            a.Nonce,
		Balance:          a.Balance,
		DelegatedAddress: a.DelegatedAddress,
	}
}

// DecodeActorRecord reads the stored actor format. V6 records contain a name
// whose code CID can only be resolved using the originating state root.
func DecodeActorRecord(raw []byte) (cbg.CBORUnmarshaler, error) {
	reader := cbg.NewCborReader(bytes.NewReader(raw))
	major, fields, err := reader.ReadHeader()
	if err != nil {
		return nil, err
	}
	if major != cbg.MajArray {
		return nil, fmt.Errorf("actor record must be a CBOR array")
	}

	var record cbg.CBORUnmarshaler
	switch fields {
	case 4:
		record = new(ActorV4)
	case 5:
		first, _, err := reader.ReadHeader()
		if err != nil {
			return nil, err
		}
		switch first {
		case cbg.MajTag:
			record = new(ActorV5)
		case cbg.MajTextString:
			record = new(ActorV6)
		default:
			return nil, fmt.Errorf("actor record must start with a code CID or type name")
		}
	default:
		return nil, fmt.Errorf("actor record has %d fields, expected 4 or 5", fields)
	}
	if err := record.UnmarshalCBOR(bytes.NewReader(raw)); err != nil {
		return nil, err
	}
	return record, nil
}
