package backupds

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/ipfs/go-datastore"
	"github.com/stretchr/testify/require"
	cbg "github.com/whyrusleeping/cbor-gen"
)

const valSize = 512 << 10

func putVals(t *testing.T, ds datastore.Datastore, start, end int) {
	for i := start; i < end; i++ {
		err := ds.Put(context.TODO(), datastore.NewKey(fmt.Sprintf("%d", i)), []byte(fmt.Sprintf("%d-%s", i, strings.Repeat("~", valSize))))
		require.NoError(t, err)
	}
}

func checkVals(t *testing.T, ds datastore.Datastore, start, end int, exist bool) {
	for i := start; i < end; i++ {
		v, err := ds.Get(context.TODO(), datastore.NewKey(fmt.Sprintf("%d", i)))
		if exist {
			require.NoError(t, err)
			expect := []byte(fmt.Sprintf("%d-%s", i, strings.Repeat("~", valSize)))
			require.EqualValues(t, expect, v)
		} else {
			require.ErrorIs(t, err, datastore.ErrNotFound)
		}
	}
}

func TestNoLogRestore(t *testing.T) {
	ds1 := datastore.NewMapDatastore()

	putVals(t, ds1, 0, 10)

	bds, err := Wrap(ds1, NoLogdir)
	require.NoError(t, err)

	var bup bytes.Buffer
	require.NoError(t, bds.Backup(context.TODO(), &bup))

	putVals(t, ds1, 10, 20)

	ds2 := datastore.NewMapDatastore()
	require.NoError(t, RestoreInto(&bup, ds2))

	checkVals(t, ds2, 0, 10, true)
	checkVals(t, ds2, 10, 20, false)
}

func TestLogRestore(t *testing.T) {
	logdir := t.TempDir()

	ds1 := datastore.NewMapDatastore()

	putVals(t, ds1, 0, 10)

	bds, err := Wrap(ds1, logdir)
	require.NoError(t, err)

	putVals(t, bds, 10, 20)

	require.NoError(t, bds.Close())

	fls, err := os.ReadDir(logdir)
	require.NoError(t, err)
	require.Equal(t, 1, len(fls))

	bf, err := os.ReadFile(filepath.Join(logdir, fls[0].Name()))
	require.NoError(t, err)

	ds2 := datastore.NewMapDatastore()
	require.NoError(t, RestoreInto(bytes.NewReader(bf), ds2))

	checkVals(t, ds2, 0, 20, true)
}

func byteStringHeader(length uint64) []byte {
	return cbg.CborEncodeMajorType(cbg.MajByteString, length)
}

func concat(parts ...[]byte) []byte {
	return bytes.Join(parts, nil)
}

// backupWithLog returns a backup with no base entries, followed by logData.
func backupWithLog(logData []byte) []byte {
	base := []byte{0x9f, 0xff}
	sum := sha256.Sum256(base)
	return concat([]byte{0x82}, base, byteStringHeader(uint64(len(sum))), sum[:], logData)
}

func marshalEntry(t *testing.T, ent Entry) []byte {
	var buf bytes.Buffer
	require.NoError(t, ent.MarshalCBOR(&buf))
	return buf.Bytes()
}

func TestRestoreCorruptLength(t *testing.T) {
	const maxAlloc = 64 << 20

	backupKey := []byte{0x82, 0x9f, 0x82}
	backupValue := concat(backupKey, byteStringHeader(1), []byte("k"))
	logKey := backupWithLog([]byte{0x83})
	logValue := concat(logKey, byteStringHeader(1), []byte("k"))

	for name, prefix := range map[string][]byte{
		"backup key":   backupKey,
		"backup value": backupValue,
		"log key":      logKey,
		"log value":    logValue,
	} {
		for _, tc := range []struct {
			name      string
			length    uint64
			truncated bool
		}{
			{"1GiB", 1 << 30, true},
			{"max allowed", maxByteStringLen, true},
			{"over max", maxByteStringLen + 1, false},
			{"max uint64", 1<<64 - 1, false},
		} {
			t.Run(name+"/"+tc.name, func(t *testing.T) {
				input := concat(prefix, byteStringHeader(tc.length), []byte("short"))

				var before, after runtime.MemStats
				runtime.ReadMemStats(&before)
				err := RestoreInto(bytes.NewReader(input), datastore.NewMapDatastore())
				runtime.ReadMemStats(&after)

				if tc.truncated {
					require.ErrorIs(t, err, io.ErrUnexpectedEOF)
				} else {
					require.ErrorContains(t, err, "byte string too long")
				}
				require.Less(t, after.TotalAlloc-before.TotalAlloc, uint64(maxAlloc))
			})
		}
	}
}

func TestReadBackupTruncatedLog(t *testing.T) {
	first := marshalEntry(t, Entry{Key: []byte("/a"), Value: []byte("first"), Timestamp: 1})
	second := marshalEntry(t, Entry{Key: []byte("/b"), Value: bytes.Repeat([]byte("~"), 300), Timestamp: 1000})

	read := func(input []byte) ([]string, bool, error) {
		var keys []string
		clean, err := ReadBackup(bytes.NewReader(input), func(key datastore.Key, _ []byte, _ bool) error {
			keys = append(keys, key.String())
			return nil
		})
		return keys, clean, err
	}

	for cut := 1; cut < len(second); cut++ {
		input := backupWithLog(concat(first, second[:cut]))

		t.Setenv("LOTUS_ALLOW_TRUNCATED_LOG", "")
		_, _, err := read(input)
		require.ErrorContains(t, err, "log entry potentially truncated", "cut at %d", cut)

		t.Setenv("LOTUS_ALLOW_TRUNCATED_LOG", "1")
		keys, clean, err := read(input)
		require.NoError(t, err, "cut at %d", cut)
		require.False(t, clean)
		require.Equal(t, []string{"/a"}, keys)
	}

	// an impossible length is corruption, which the override doesn't cover
	_, _, err := read(backupWithLog(concat(first, []byte{0x83}, byteStringHeader(maxByteStringLen+1))))
	require.ErrorContains(t, err, "byte string too long")
}

// stutterReader returns (0, nil) before each byte, as io.Reader permits.
type stutterReader struct {
	r    io.Reader
	skip bool
}

func (s *stutterReader) Read(p []byte) (int, error) {
	s.skip = !s.skip
	if s.skip || len(p) == 0 {
		return 0, nil
	}
	return s.r.Read(p[:1])
}

func TestReadBackupShortReads(t *testing.T) {
	ds := datastore.NewMapDatastore()
	require.NoError(t, ds.Put(context.TODO(), datastore.NewKey("/base"), []byte("value")))
	require.NoError(t, ds.Put(context.TODO(), datastore.NewKey("/empty"), []byte{}))

	bds, err := Wrap(ds, NoLogdir)
	require.NoError(t, err)

	var bup bytes.Buffer
	require.NoError(t, bds.Backup(context.TODO(), &bup))
	input := concat(bup.Bytes(), marshalEntry(t, Entry{Key: []byte("/log"), Value: []byte("entry"), Timestamp: -1}))

	for name, r := range map[string]io.Reader{
		"one byte": iotest.OneByteReader(bytes.NewReader(input)),
		"stutter":  &stutterReader{r: bytes.NewReader(input)},
		"data err": iotest.DataErrReader(bytes.NewReader(input)),
	} {
		t.Run(name, func(t *testing.T) {
			restored := datastore.NewMapDatastore()
			require.NoError(t, RestoreInto(r, restored))

			for key, expect := range map[string]string{"/base": "value", "/empty": "", "/log": "entry"} {
				v, err := restored.Get(context.TODO(), datastore.NewKey(key))
				require.NoError(t, err)
				require.Equal(t, expect, string(v))
			}
		})
	}
}

func TestReadByteStringSizes(t *testing.T) {
	for _, size := range []int{0, 1, byteStringChunk - 1, byteStringChunk, byteStringChunk + 1, 2 * byteStringChunk, 5*byteStringChunk + 3} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			data := make([]byte, size)
			for i := range data {
				data[i] = byte(i % 251)
			}

			r := bytes.NewReader(concat(byteStringHeader(uint64(size)), data, []byte("rest")))
			got, err := readByteString(r, make([]byte, 8))
			require.NoError(t, err)
			require.True(t, bytes.Equal(data, got))
			require.Equal(t, len("rest"), r.Len())
		})
	}
}
