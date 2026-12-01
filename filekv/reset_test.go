package filekv

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/rs/xid"
	"github.com/stretchr/testify/require"
)

func scanKeys(t *testing.T, fdb *FileDB) []string {
	t.Helper()
	var keys []string
	require.NoError(t, fdb.Scan(func(k, _ []byte) error {
		keys = append(keys, string(k))
		return nil
	}))
	return keys
}

func TestResetStartsAFreshDatabase(t *testing.T) {
	for _, compress := range []bool{false, true} {
		options := DefaultOptions
		options.Path = filepath.Join(os.TempDir(), xid.New().String())
		options.Compress = compress
		fdb, err := Open(options)
		require.NoError(t, err)
		defer fdb.Close()

		_, err = fdb.Merge([]string{"a", "b"})
		require.NoError(t, err)
		require.NoError(t, fdb.Process())
		require.Equal(t, []string{"a", "b"}, scanKeys(t, fdb))

		require.NoError(t, fdb.Reset())

		_, err = fdb.Merge([]string{"c", "d"})
		require.NoError(t, err)
		require.NoError(t, fdb.Process())
		require.Equal(t, []string{"c", "d"}, scanKeys(t, fdb), "compress=%v", compress)
	}
}
