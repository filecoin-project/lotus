package types

import "github.com/ipfs/go-cid"

// StateTreeVersion is the version of the state tree itself, independent of the
// network version or the actors version.
type StateTreeVersion uint64

const (
	// StateTreeVersion0 corresponds to actors < v2.
	StateTreeVersion0 StateTreeVersion = iota
	// StateTreeVersion1 corresponds to actors v2
	StateTreeVersion1
	// StateTreeVersion2 corresponds to actors v3.
	StateTreeVersion2
	// StateTreeVersion3 corresponds to actors v4.
	StateTreeVersion3
	// StateTreeVersion4 corresponds to actors v5 through v9.
	StateTreeVersion4
	// StateTreeVersion5 corresponds to actors v10 through v19.
	StateTreeVersion5
	// StateTreeVersion6 stores actor type names and links ActorTypes from Info.
	StateTreeVersion6
)

type StateRoot struct {
	// State tree version.
	Version StateTreeVersion
	// Actors tree. The structure depends on the state root version.
	Actors cid.Cid
	// Info links StateInfo0 in V1–V5 and the bundle's ActorTypes block in V6.
	Info cid.Cid
}

type StateInfo0 struct{} // TODO: version this.
