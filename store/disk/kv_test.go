package disk

import (
	"crypto/rand"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/projectdiscovery/hmap/filekv"
	fileutil "github.com/projectdiscovery/utils/file"
	stringsutil "github.com/projectdiscovery/utils/strings"
	"github.com/stretchr/testify/require"
)

func TestKV(t *testing.T) {
	testOperations := TestOperations{
		Set:    true,
		Get:    true,
		Scan:   true,
		Delete: true,
	}
	var db DB
	// bbolt
	dbpath, _ := utiltestGetPath(t)
	dbpath = filepath.Join(dbpath, "boltdb")
	db, err := OpenBoltDBB(dbpath)
	require.Nil(t, err)
	db.(*BBoltDB).BucketName = "test"
	utiltestOperations(t, db, 100, testOperations)
	utiltestRemoveDb(t, db, dbpath)

	// pogreb
	dbpath, _ = utiltestGetPath(t)
	db, err = OpenPogrebDB(dbpath)
	if runtime.GOOS == "windows" && stringsutil.EqualFoldAny(runtime.GOARCH, "arm", "arm64") {
		require.ErrorIs(t, ErrNotSupported, err)
	} else {
		require.Nil(t, err)
	}
	utiltestOperations(t, db, 100, testOperations)
	utiltestRemoveDb(t, db, dbpath)

	// leveldb
	dbpath, _ = utiltestGetPath(t)
	db, err = OpenLevelDB(dbpath)
	require.Nil(t, err)
	utiltestOperations(t, db, 100, testOperations)
	utiltestRemoveDb(t, db, dbpath)

	// buntdb
	dbpath, _ = utiltestGetPath(t)
	dbpath = filepath.Join(dbpath, "buntdb")
	db, err = OpenBuntDB(dbpath)
	require.Nil(t, err)
	utiltestOperations(t, db, 100, testOperations)
	utiltestRemoveDb(t, db, dbpath)
}

func TestFileKV(t *testing.T) {
	dbpath, _ := fileutil.GetTempFileName()
	_ = os.RemoveAll(dbpath)
	opts := filekv.DefaultOptions
	opts.Cleanup = true
	opts.Compress = true
	opts.Path = dbpath

	fkv, err := filekv.Open(opts)
	require.Nil(t, err)
	_, _ = fkv.Merge([]string{"a", "b"}, []string{"b", "c"})
	_ = fkv.Process()
	count := 0
	_ = fkv.Scan(func(b1, b2 []byte) error {
		count++
		return nil
	})
	require.Equalf(t, 3, count, "wanted 3 but got %d", count)
}

func TestScanPrefixAndOffset(t *testing.T) {
	keys := []string{"a1", "b1", "b2", "c1"}
	scan := func(t *testing.T, db DB, opt ScannerOptions) []string {
		var got []string
		opt.Handler = func(k, v []byte) error {
			require.Equal(t, "v"+string(k), string(v))
			got = append(got, string(k))
			return nil
		}
		require.Nil(t, db.Scan(opt))
		return got
	}

	sorted := map[string]func(dir string) (DB, error){
		"leveldb": func(dir string) (DB, error) { return OpenLevelDB(dir) },
		"bbolt": func(dir string) (DB, error) {
			db, err := OpenBoltDBB(filepath.Join(dir, "bbolt"))
			if err == nil {
				db.BucketName = "test"
			}
			return db, err
		},
		"buntdb": func(dir string) (DB, error) { return OpenBuntDB(filepath.Join(dir, "buntdb")) },
	}
	for name, open := range sorted {
		t.Run(name, func(t *testing.T) {
			db, err := open(t.TempDir())
			require.Nil(t, err)
			defer db.Close()
			for _, k := range keys {
				require.Nil(t, db.Set(k, []byte("v"+k), time.Hour))
			}

			require.Equal(t, []string{"b1", "b2"}, scan(t, db, ScannerOptions{Prefix: "b"}))
			require.Equal(t, []string{"b2"}, scan(t, db, ScannerOptions{Prefix: "b", Offset: "b1"}))
			require.Equal(t, []string{"b1", "b2"}, scan(t, db, ScannerOptions{Prefix: "b", Offset: "b1", IncludeOffset: true}))
			// an offset that is not a key skips nothing
			require.Equal(t, []string{"b1", "b2", "c1"}, scan(t, db, ScannerOptions{Offset: "b0"}))
			// an offset past the prefix range finds nothing
			require.Empty(t, scan(t, db, ScannerOptions{Prefix: "b", Offset: "c"}))
			require.Empty(t, scan(t, db, ScannerOptions{Prefix: "b", Offset: "z"}))
		})
	}

	if OpenPogrebDB == nil || (runtime.GOOS == "windows" && stringsutil.EqualFoldAny(runtime.GOARCH, "arm", "arm64")) {
		return
	}
	// pogreb iterates in no particular order and has no offset
	t.Run("pogreb", func(t *testing.T) {
		db, err := OpenPogrebDB(t.TempDir())
		require.Nil(t, err)
		defer db.Close()
		for _, k := range keys {
			require.Nil(t, db.Set(k, []byte("v"+k), time.Hour))
		}
		require.ElementsMatch(t, []string{"b1", "b2"}, scan(t, db, ScannerOptions{Prefix: "b"}))
	})
}

// with several sorted tables on disk, goleveldb panics on a range whose start
// is after its limit
func TestLevelDBScanOffsetPastPrefix(t *testing.T) {
	dir := t.TempDir()
	db, err := OpenLevelDB(dir)
	require.Nil(t, err)
	val := make([]byte, 200*1024)
	for i := 0; i < 300; i++ {
		_, err := rand.Read(val)
		require.Nil(t, err)
		require.Nil(t, db.Set(fmt.Sprintf("c%03d", i), val, time.Hour))
	}
	db.Close()
	db, err = OpenLevelDB(dir)
	require.Nil(t, err)
	defer db.Close()

	for _, offset := range []string{"c", "c150", "z"} {
		count := 0
		require.Nil(t, db.Scan(ScannerOptions{Prefix: "b", Offset: offset, Handler: func(k, v []byte) error {
			count++
			return nil
		}}))
		require.Zero(t, count, offset)
	}
}
