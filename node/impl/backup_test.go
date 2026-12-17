package impl

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/ipfs/go-datastore"
	"github.com/stretchr/testify/require"

	"github.com/filecoin-project/lotus/lib/backupds"
)

func TestBackupBasePath(t *testing.T) {
	ctx := context.Background()

	root := t.TempDir()
	base := filepath.Join(root, "backups")
	sibling := filepath.Join(root, "backups-old")
	require.NoError(t, os.Mkdir(base, 0755))
	require.NoError(t, os.Mkdir(sibling, 0755))
	t.Setenv("LOTUS_BACKUP_BASE_PATH", base)

	bds, err := backupds.Wrap(datastore.NewMapDatastore(), backupds.NoLogdir)
	require.NoError(t, err)

	inside := filepath.Join(base, "node.bak")
	require.NoError(t, backup(ctx, bds, inside))
	require.FileExists(t, inside)

	// Sharing the base path's string prefix does not put a path inside it.
	for _, outside := range []string{
		filepath.Join(sibling, "node.bak"),
		base + ".bak",
		filepath.Join(base, "..", "node.bak"),
	} {
		require.ErrorContains(t, backup(ctx, bds, outside), "must be inside base path", outside)
		require.NoFileExists(t, outside)
	}
}

func TestBackupTruncatesExistingFile(t *testing.T) {
	ctx := context.Background()

	base := t.TempDir()
	t.Setenv("LOTUS_BACKUP_BASE_PATH", base)
	fpath := filepath.Join(base, "node.bak")

	writeBackup := func(keys int) {
		child := datastore.NewMapDatastore()
		for i := 0; i < keys; i++ {
			require.NoError(t, child.Put(ctx, datastore.NewKey(fmt.Sprintf("/k/%04d", i)), bytes.Repeat([]byte{0xab}, 256)))
		}
		bds, err := backupds.Wrap(child, backupds.NoLogdir)
		require.NoError(t, err)
		require.NoError(t, backup(ctx, bds, fpath))
	}

	writeBackup(64)
	writeBackup(1)

	// The checksum covers only the key/value array, so bytes a longer backup
	// left past the end of a shorter one are read back as log entries instead
	// of failing verification.
	f, err := os.Open(fpath)
	require.NoError(t, err)
	defer f.Close() //nolint:errcheck

	var keys []string
	_, err = backupds.ReadBackup(f, func(key datastore.Key, _ []byte, _ bool) error {
		keys = append(keys, key.String())
		return nil
	})
	require.NoError(t, err)
	require.Equal(t, []string{"/k/0000"}, keys)
}
