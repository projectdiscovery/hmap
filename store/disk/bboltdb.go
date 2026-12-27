package disk

import (
	"bytes"
	"strconv"
	"sync"
	"time"

	"github.com/pkg/errors"

	bolt "go.etcd.io/bbolt"
)

// BBoltDB - represents a bbolt db implementation
type BBoltDB struct {
	db *bolt.DB
	sync.RWMutex
	BucketName string
}

// OpenBoltDB - Opens the specified path
func OpenBoltDBB(path string) (*BBoltDB, error) {
	db, err := bolt.Open(path, 0600, nil)
	if err != nil {
		return nil, err
	}

	bbdb := new(BBoltDB)
	bbdb.db = db

	return bbdb, nil
}

// Size - returns the size of the database in bytes
func (b *BBoltDB) Size() int64 {
	// not implemented
	return 0
}

// Close ...
func (b *BBoltDB) Close() {
	_ = b.db.Close()
}

// GC - runs the garbage collector
func (b *BBoltDB) GC() error {
	return ErrNotImplemented
}

// Incr - increment the key by the specified value
func (b *BBoltDB) Incr(k string, by int64) (int64, error) {
	return 0, ErrNotImplemented
}

func (b *BBoltDB) set(k, v []byte, ttl time.Duration) error {
	return b.db.Update(func(tx *bolt.Tx) error {
		var expires int64
		if ttl > 0 {
			expires = time.Now().Add(ttl).Unix()
		}
		b, err := tx.CreateBucketIfNotExists([]byte(b.BucketName))
		if err != nil {
			return err
		}
		expiresBytes := append(intToByteSlice(expires), expSeparator[:]...)
		v = append(expiresBytes, v...)
		return b.Put(k, v)
	})
}

// Set - sets a key with the specified value and optional ttl
func (b *BBoltDB) Set(k string, v []byte, ttl time.Duration) error {
	return b.set([]byte(k), v, ttl)
}

// MSet - sets multiple key-value pairs
func (b *BBoltDB) MSet(data map[string][]byte) error {
	return ErrNotImplemented
}

func (b *BBoltDB) get(k string) ([]byte, error) {
	var data []byte
	expired := false

	err := b.db.Update(func(tx *bolt.Tx) error {
		b, err := tx.CreateBucketIfNotExists([]byte(b.BucketName))
		if err != nil {
			return err
		}
		item := b.Get([]byte(k))
		if item == nil {
			return ErrNoData
		}
		parts := bytes.SplitN(item, []byte(expSeparator), 2)
		expires, actual := parts[0], parts[1]
		if exp, _ := strconv.Atoi(string(expires)); exp > 0 && int(time.Now().Unix()) >= exp {
			expired = true
			return b.Delete([]byte(k))
		}
		// the value is only valid during the transaction
		data = bytes.Clone(actual)
		return nil
	})
	if err != nil {
		return nil, err
	}
	if expired {
		return nil, ErrNoData
	}
	return data, nil
}

// Get - fetches the value of the specified k
func (b *BBoltDB) Get(k string) ([]byte, error) {
	return b.get(k)
}

// MGet - fetch multiple values of the specified keys
func (b *BBoltDB) MGet(keys []string) [][]byte {
	var data [][]byte
	for _, key := range keys {
		val, err := b.get(key)
		if err != nil {
			data = append(data, []byte{})
			continue
		}
		data = append(data, val)
	}
	return data
}

// TTL - returns the time to live of the specified key's value
func (b *BBoltDB) TTL(key string) int64 {
	var exp int
	err := b.db.View(func(tx *bolt.Tx) error {
		bucket := tx.Bucket([]byte(b.BucketName))
		if bucket == nil {
			return ErrNoData
		}
		item := bucket.Get([]byte(key))
		if item == nil {
			return ErrNoData
		}
		// read the expiration from the stored value, which still has it
		parts := bytes.SplitN(item, []byte(expSeparator), 2)
		exp, _ = strconv.Atoi(string(parts[0]))
		return nil
	})
	if err != nil {
		return -2
	}

	if exp == 0 {
		return -1
	}

	now := time.Now().Unix()
	if now >= int64(exp) {
		return -2
	}

	return int64(exp) - now
}

// MDel - removes key(s) from the store
func (b *BBoltDB) MDel(keys []string) error {
	return ErrNotImplemented
}

// Del - removes key from the store
func (b *BBoltDB) Del(key string) error {
	return b.db.Update(func(tx *bolt.Tx) error {
		b, err := tx.CreateBucketIfNotExists([]byte(b.BucketName))
		if err != nil {
			return err
		}
		return b.Delete([]byte(key))
	})
}

// Scan - iterate over the whole store using the handler function
func (b *BBoltDB) Scan(scannerOpt ScannerOptions) error {
	// keys are sorted, so start at the offset or at the first key with the
	// prefix, whichever comes later, and stop at the first key without the
	// prefix
	start := scannerOpt.Prefix
	if scannerOpt.Offset > start {
		start = scannerOpt.Offset
	}
	return b.db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(b.BucketName))
		if b == nil {
			return errors.New("bucket not found")
		}
		c := b.Cursor()
		key, val := c.First()
		if start != "" {
			key, val = c.Seek([]byte(start))
		}
		for ; key != nil; key, val = c.Next() {
			if scannerOpt.Prefix != "" && !bytes.HasPrefix(key, []byte(scannerOpt.Prefix)) {
				break
			}
			if !scannerOpt.IncludeOffset && scannerOpt.Offset != "" && string(key) == scannerOpt.Offset {
				continue
			}
			parts := bytes.SplitN(val, []byte(expSeparator), 2)
			data := val
			if len(parts) == 2 {
				data = parts[1]
			}
			if scannerOpt.Handler(key, data) != nil {
				break
			}
		}
		return nil
	})
}
