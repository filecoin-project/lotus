package readerutil

import (
	"errors"
	"io"
	"os"
	"strings"
	"testing"
)

func TestNegativeSeekPreservesPosition(t *testing.T) {
	r := NewReadSeekerFromReaderAt(strings.NewReader("prefixdata"), 6)
	if _, err := r.Seek(2, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		offset int64
		whence int
	}{{-1, io.SeekStart}, {-3, io.SeekCurrent}} {
		if _, err := r.Seek(tc.offset, tc.whence); !errors.Is(err, os.ErrInvalid) {
			t.Fatalf("Seek(%d, %d) error = %v, want ErrInvalid", tc.offset, tc.whence, err)
		}
		if pos, err := r.Seek(0, io.SeekCurrent); err != nil || pos != 2 {
			t.Fatalf("position after rejected seek = %d, %v", pos, err)
		}
	}
	buf := make([]byte, 2)
	if _, err := io.ReadFull(r, buf); err != nil {
		t.Fatal(err)
	}
	if string(buf) != "ta" {
		t.Fatalf("read %q, want ta", buf)
	}
}
