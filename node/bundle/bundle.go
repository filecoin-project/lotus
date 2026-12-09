package bundle

import (
	"bytes"
	"context"
	"io"
	"os"

	"github.com/ipfs/go-cid"
	cbor "github.com/ipfs/go-ipld-cbor"
	ipld "github.com/ipfs/go-ipld-format"
	logging "github.com/ipfs/go-log/v2"
	"github.com/ipld/go-car"
	"golang.org/x/xerrors"

	actorstypes "github.com/filecoin-project/go-state-types/actors"
	"github.com/filecoin-project/go-state-types/builtin"
	"github.com/filecoin-project/go-state-types/manifest"

	"github.com/filecoin-project/lotus/blockstore"
	"github.com/filecoin-project/lotus/build"
	"github.com/filecoin-project/lotus/build/buildconstants"
	"github.com/filecoin-project/lotus/chain/actors"
	"github.com/filecoin-project/lotus/chain/state"
	"github.com/filecoin-project/lotus/chain/types"
)

var log = logging.Logger("bundle")

func LoadBundleFromFile(ctx context.Context, bs blockstore.Blockstore, path string) (cid.Cid, error) {
	f, err := os.Open(path)
	if err != nil {
		return cid.Undef, xerrors.Errorf("error opening bundle %q for builtin-actors: %w", path, err)
	}
	defer f.Close() //nolint

	return LoadBundle(ctx, bs, f)
}

func LoadBundle(ctx context.Context, bs blockstore.Blockstore, r io.Reader) (cid.Cid, error) {
	hdr, err := car.LoadCar(ctx, bs, r)
	if err != nil {
		return cid.Undef, xerrors.Errorf("error loading builtin actors bundle: %w", err)
	}

	if len(hdr.Roots) != 1 {
		return cid.Undef, xerrors.Errorf("expected one root when loading actors bundle, got %d", len(hdr.Roots))
	}
	return hdr.Roots[0], nil
}

// LoadBundles loads the bundles for the specified actor versions into the passed blockstore, if and
// only if the bundle's manifest is not already present in the blockstore.
func LoadBundles(ctx context.Context, bs blockstore.Blockstore, versions ...actorstypes.Version) error {
	for _, av := range versions {
		// No bundles before version 8.
		if av < actorstypes.Version8 {
			continue
		}

		manifestCid, ok := actors.GetManifest(av)
		if !ok {
			// All manifests are registered on start, so this must succeed.
			return xerrors.Errorf("unknown actor version v%d", av)
		}
		log.Infof("manifest cid: %s", manifestCid)

		if haveManifest, err := bs.Has(ctx, manifestCid); err != nil {
			return xerrors.Errorf("blockstore error when loading manifest %s: %w", manifestCid, err)
		} else if haveManifest {
			// We already have the manifest, and therefore everything under it.
			continue
		}

		if err := loadBundleForVersion(ctx, bs, av, manifestCid); err != nil {
			return err
		}
	}

	return nil
}

func loadBundleForVersion(ctx context.Context, bs blockstore.Blockstore, av actorstypes.Version, expected cid.Cid) error {
	var root cid.Cid
	var err error
	if path, ok := build.BundleOverrides[av]; ok {
		root, err = LoadBundleFromFile(ctx, bs, path)
	} else if embedded, ok := build.GetEmbeddedBuiltinActorsBundle(av, buildconstants.NetworkBundle); ok {
		root, err = LoadBundle(ctx, bs, bytes.NewReader(embedded))
	} else {
		return xerrors.Errorf("bundle for actors version v%d not found", av)
	}
	if err != nil {
		return err
	}
	if root != expected {
		return xerrors.Errorf("expected manifest for actors version %d does not match actual: %s != %s", av, expected, root)
	}
	return nil
}

// LoadGenesisBundle loads the bundle for the actors version the genesis state is based on, if that's
// a wasm bundle version (v8 or later).
// A V6 root identifies its exact bundle, even when a genesis CAR omits the Wasm blocks.
// For older trees the system actor code identifies the bundle if it is known to this build.
func LoadGenesisBundle(ctx context.Context, bs blockstore.Blockstore, genesis *types.BlockHeader) error {
	cst := cbor.NewCborStore(bs)
	var root types.StateRoot
	if err := cst.Get(ctx, genesis.ParentStateRoot, &root); err == nil && root.Version == types.StateTreeVersion6 {
		// Opening the tree would require a manifest that may still need to be installed.
		var table builtin.ActorTypes
		if err := cst.Get(ctx, root.Info, &table); err != nil {
			return xerrors.Errorf("reading genesis ActorTypes %s: %w", root.Info, err)
		}
		if err := checkGenesisBundle(ctx, bs, table.Manifest); err == nil {
			return nil
		} else if !ipld.IsNotFound(err) {
			return err
		} else if installed, ok := actors.GetManifest(actorstypes.Version(table.ActorsVersion)); !ok || installed != table.Manifest {
			return xerrors.Errorf("genesis requires manifest %s for actors v%d and no matching bundle is configured: %w", table.Manifest, table.ActorsVersion, err)
		}
		if err := loadBundleForVersion(ctx, bs, actorstypes.Version(table.ActorsVersion), table.Manifest); err != nil {
			return err
		}
		return checkGenesisBundle(ctx, bs, table.Manifest)
	}

	st, err := state.LoadStateTree(cst, genesis.ParentStateRoot)
	if err != nil {
		return xerrors.Errorf("loading genesis state tree: %w", err)
	}
	sys, err := st.GetActor(builtin.SystemActorAddr)
	if err != nil {
		return xerrors.Errorf("loading genesis system actor: %w", err)
	}

	_, av, ok := actors.GetActorMetaByCode(sys.Code)
	if !ok {
		return nil
	}
	if err := LoadBundles(ctx, bs, av); err != nil {
		return xerrors.Errorf("loading actors v%d bundle for genesis: %w", av, err)
	}
	return nil
}

// A genesis CAR can include the manifest and omit the Wasm it links to.
func checkGenesisBundle(ctx context.Context, bs blockstore.Blockstore, root cid.Cid) error {
	codes, err := manifest.LoadForStateTreeV6(ctx, cbor.NewCborStore(bs), root)
	if err != nil {
		return err
	}
	for code := range codes.ByCode {
		has, err := bs.Has(ctx, code)
		if err != nil {
			return err
		}
		if !has {
			return ipld.ErrNotFound{Cid: code}
		}
	}
	return nil
}
