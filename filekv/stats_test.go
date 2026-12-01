package filekv

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/rs/xid"
	"github.com/stretchr/testify/require"
)

func TestStatsCountEachItemOnce(t *testing.T) {
	options := DefaultOptions
	options.Path = filepath.Join(os.TempDir(), xid.New().String())
	fdb, err := Open(options)
	require.NoError(t, err)
	defer fdb.Close()

	_, err = fdb.Merge([]string{"a", "b", "c"})
	require.NoError(t, err)
	require.NoError(t, fdb.Process())
	require.EqualValues(t, 3, fdb.stats.NumberOfItems)
}
