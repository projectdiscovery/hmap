package disk

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func openTestBoltDB(t *testing.T) *BBoltDB {
	t.Helper()
	db, err := OpenBoltDBB(filepath.Join(t.TempDir(), "boltdb"))
	require.NoError(t, err)
	db.BucketName = "test"
	t.Cleanup(db.Close)
	return db
}

func TestBBoltDBGetExpired(t *testing.T) {
	db := openTestBoltDB(t)

	require.NoError(t, db.Set("key", []byte("value"), time.Second))
	time.Sleep(1500 * time.Millisecond)

	data, err := db.Get("key")
	require.ErrorIs(t, err, ErrNoData)
	require.Nil(t, data)

	// the expired key is removed from the store
	_, err = db.Get("key")
	require.ErrorIs(t, err, ErrNoData)
	require.Equal(t, int64(-2), db.TTL("key"))
}

func TestBBoltDBTTL(t *testing.T) {
	db := openTestBoltDB(t)

	require.Equal(t, int64(-2), db.TTL("missing"))

	require.NoError(t, db.Set("no-ttl", []byte("value"), 0))
	require.Equal(t, int64(-1), db.TTL("no-ttl"))

	require.NoError(t, db.Set("ttl", []byte("value"), time.Hour))
	ttl := db.TTL("ttl")
	require.Greater(t, ttl, int64(3500))
	require.LessOrEqual(t, ttl, int64(3600))

	// a numeric value must not be read as the expiration
	require.NoError(t, db.Set("numeric", []byte("5"), time.Hour))
	require.Greater(t, db.TTL("numeric"), int64(3500))
}
