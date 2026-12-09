package filekv

import (
	"path/filepath"
	"strings"
	"testing"
)

func openTest(t *testing.T, dedupe Strategy) *FileDB {
	t.Helper()
	options := DefaultOptions
	options.Dedupe = dedupe
	options.Path = filepath.Join(t.TempDir(), "db")
	fdb, err := Open(options)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(fdb.Close)
	return fdb
}

// An empty input is valid for every dedupe strategy, including the default
// LRU, which cannot be created with size zero.
func TestProcessEmpty(t *testing.T) {
	for _, strategy := range []Strategy{None, MemoryMap, MemoryLRU, MemoryFilter, DiskFilter} {
		fdb := openTest(t, strategy)
		if err := fdb.Process(); err != nil {
			t.Errorf("strategy %d: %v", strategy, err)
		}
	}
}

// A line longer than BufferSize must be reported, not end the input silently.
func TestLongLineIsReported(t *testing.T) {
	old := BufferSize
	BufferSize = 64
	defer func() { BufferSize = old }()

	fdb := openTest(t, MemoryLRU)
	long := strings.Repeat("x", 100)
	if _, err := fdb.MergeReader(strings.NewReader("a\n" + long + "\nz\n")); err == nil {
		t.Error("MergeReader: want an error for a line longer than the buffer")
	}

	fdb = openTest(t, MemoryLRU)
	if _, err := fdb.Merge([]string{"a", long, "z"}); err != nil {
		t.Fatal(err)
	}
	if err := fdb.Process(); err == nil {
		t.Error("Process: want an error for a line longer than the buffer")
	}
}
