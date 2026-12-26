package hybrid

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/projectdiscovery/hmap/store/disk"
)

// slowDisk calls afterGet between reading a key and returning it.
type slowDisk struct {
	disk.DB
	afterGet func()
}

func (d *slowDisk) Get(k string) ([]byte, error) {
	v, err := d.DB.Get(k)
	if d.afterGet != nil {
		d.afterGet()
	}
	return v, err
}

// A Get that loads a key from disk must not undo a change of the key that
// happens in the meantime.
func TestHybridGetFromDiskKeepsConcurrentChange(t *testing.T) {
	for _, tt := range []struct {
		name   string
		change func(hm *HybridMap) error
		want   string
		found  bool
	}{
		{"set", func(hm *HybridMap) error { return hm.Set("k", []byte("new")) }, "new", true},
		{"set on disk", func(hm *HybridMap) error {
			hm.forceDisk.Store(true)
			return hm.Set("k", []byte("new"))
		}, "new", true},
		{"delete", func(hm *HybridMap) error { return hm.Del("k") }, "", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			hm := newExpiringHybrid(t, time.Minute)
			if err := hm.diskmap.Set("k", []byte("old"), 0); err != nil {
				t.Fatal(err)
			}

			changed := make(chan error, 1)
			slow := &slowDisk{DB: hm.diskmap}
			slow.afterGet = func() {
				slow.afterGet = nil
				go func() { changed <- tt.change(hm) }()
				// the change is done here, or it waits for this Get
				select {
				case err := <-changed:
					changed <- err
				case <-time.After(100 * time.Millisecond):
				}
			}
			hm.diskmap = slow

			hm.Get("k")
			if err := <-changed; err != nil {
				t.Fatal(err)
			}
			if v, ok := hm.Get("k"); ok != tt.found || string(v) != tt.want {
				t.Errorf("got %q %v, want %q %v", v, ok, tt.want, tt.found)
			}
		})
	}
}

// After every key was set again while it was read, no key has its old value.
func TestHybridConcurrentGetAndSet(t *testing.T) {
	const keys = 2000
	hm := newExpiringHybrid(t, time.Minute)
	for i := range keys {
		if err := hm.diskmap.Set(fmt.Sprint(i), []byte("old"), 0); err != nil {
			t.Fatal(err)
		}
	}
	for i := range keys {
		var wg sync.WaitGroup
		for range 2 {
			wg.Go(func() { hm.Get(fmt.Sprint(i)) })
		}
		wg.Go(func() {
			if err := hm.Set(fmt.Sprint(i), []byte("new")); err != nil {
				t.Error(err)
			}
		})
		wg.Wait()
	}
	lost := 0
	for i := range keys {
		if v, _ := hm.Get(fmt.Sprint(i)); string(v) != "new" {
			lost++
		}
	}
	if lost > 0 {
		t.Errorf("%d of %d keys have their old value", lost, keys)
	}
}
