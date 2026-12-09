package cache

import (
	"testing"
	"time"
)

// Scan skips expired items, like Get and CloneItems.
func TestScanSkipsExpired(t *testing.T) {
	c := New(time.Hour, 0)
	c.SetWithExpiration("gone", []byte("1"), time.Millisecond)
	c.Set("kept", []byte("2"))
	time.Sleep(20 * time.Millisecond)
	var keys []string
	c.Scan(func(k, v []byte) error {
		keys = append(keys, string(k))
		return nil
	})
	if len(keys) != 1 || keys[0] != "kept" {
		t.Errorf("scanned %v, want [kept]", keys)
	}
}
