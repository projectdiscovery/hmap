package hybrid

import (
	"fmt"
	"testing"
	"time"
)

func newExpiringHybrid(t *testing.T, expiration time.Duration) *HybridMap {
	t.Helper()
	// no janitor: the tests sweep the memory map themselves
	hm, err := New(Options{Type: Hybrid, DBType: LevelDB, Path: t.TempDir(), Cleanup: true, MemoryExpirationTime: expiration})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = hm.Close() })
	return hm
}

// The memory expiration decides when an item moves to disk, not when it is
// gone: until the sweep has moved it, Get and Scan still have to find it.
func TestHybridFindsExpiredItemBeforeSweep(t *testing.T) {
	hm := newExpiringHybrid(t, 10*time.Millisecond)
	if err := hm.Set("k", []byte("v")); err != nil {
		t.Fatal(err)
	}
	time.Sleep(30 * time.Millisecond)

	scanned := map[string]string{}
	hm.Scan(func(k, v []byte) error {
		scanned[string(k)] = string(v)
		return nil
	})
	if scanned["k"] != "v" {
		t.Errorf("Scan before the sweep: got %v, want k=v", scanned)
	}
	if v, ok := hm.Get("k"); !ok || string(v) != "v" {
		t.Errorf("Get before the sweep: got %q %v, want v", v, ok)
	}
}

// The disk holds the value of the last sweep, which is older than an expired
// memory copy.
func TestHybridExpiredItemIsNewerThanDisk(t *testing.T) {
	hm := newExpiringHybrid(t, 10*time.Millisecond)
	for _, v := range []string{"old", "new"} {
		if err := hm.Set("k", []byte(v)); err != nil {
			t.Fatal(err)
		}
		time.Sleep(30 * time.Millisecond)
		if v == "old" {
			hm.memorymap.DeleteExpired()
		}
	}
	if v, ok := hm.Get("k"); !ok || string(v) != "new" {
		t.Errorf("got %q %v, want new", v, ok)
	}
}

// While the sweep moves items to disk, each of them is still found.
func TestHybridFindsItemsDuringSweep(t *testing.T) {
	const items = 5000
	hm := newExpiringHybrid(t, 10*time.Millisecond)
	for i := range items {
		if err := hm.Set(fmt.Sprint(i), []byte("v")); err != nil {
			t.Fatal(err)
		}
	}
	time.Sleep(30 * time.Millisecond)

	swept := make(chan struct{})
	go func() {
		defer close(swept)
		hm.memorymap.DeleteExpired()
	}()
	for i, done := 0, false; !done; i++ {
		select {
		case <-swept:
			done = true
		default:
		}
		if _, ok := hm.Get(fmt.Sprint(i % items)); !ok {
			t.Fatalf("item %d not found during the sweep", i%items)
		}
	}
}

// A value set while the sweep is running has not been moved to disk, so the
// sweep must not drop it, even if it has expired before the sweep ends.
func TestHybridKeepsItemSetDuringSweep(t *testing.T) {
	const expiration = 10 * time.Millisecond
	hm := newExpiringHybrid(t, expiration)
	if err := hm.Set("k", []byte("old")); err != nil {
		t.Fatal(err)
	}
	time.Sleep(3 * expiration)

	hm.memorymap.OnEvicted(func(k string, v interface{}) {
		if err := hm.diskmap.Set(k, v.([]byte), 0); err != nil {
			t.Error(err)
		}
		if err := hm.Set(k, []byte("new")); err != nil {
			t.Error(err)
		}
		// the rest of the sweep takes longer than the expiration
		time.Sleep(3 * expiration)
	})
	hm.memorymap.DeleteExpired()

	if v, ok := hm.Get("k"); !ok || string(v) != "new" {
		t.Errorf("got %q %v, want new", v, ok)
	}
}
