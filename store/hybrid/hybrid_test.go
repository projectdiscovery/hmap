package hybrid

import (
	"errors"
	"runtime"
	"sync"
	"testing"
	"time"
)

// A memory-only map has no disk: the memory guard must not make Set panic.
func TestMemoryMapForceDiskWithoutDisk(t *testing.T) {
	hm, err := New(Options{Type: Memory, MemoryGuardForceDisk: true})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = hm.Close() }()
	if err := hm.Set("k", []byte("v")); err != nil {
		t.Fatal(err)
	}
	if v, ok := hm.Get("k"); !ok || string(v) != "v" {
		t.Errorf("got %q %v", v, ok)
	}
}

// A value written to disk while the guard is active replaces the memory copy.
func TestHybridForceDiskReplacesMemoryCopy(t *testing.T) {
	hm, err := New(Options{Type: Hybrid, DBType: LevelDB, Path: t.TempDir(), Cleanup: true, MemoryExpirationTime: time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = hm.Close() }()
	if err := hm.Set("k", []byte("old")); err != nil {
		t.Fatal(err)
	}
	hm.forceDisk.Store(true)
	if err := hm.Set("k", []byte("new")); err != nil {
		t.Fatal(err)
	}
	if v, ok := hm.Get("k"); !ok || string(v) != "new" {
		t.Errorf("got %q %v, want new", v, ok)
	}
}

// The memory guard changes the setting while Set reads it; run with -race.
func TestMemoryGuardRace(t *testing.T) {
	hm, err := New(Options{Type: Hybrid, DBType: LevelDB, Path: t.TempDir(), Cleanup: true, MemoryGuard: true, MemoryGuardTime: time.Millisecond, MaxMemorySize: 1 << 40})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = hm.Close() }()
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 200; j++ {
				_ = hm.Set("k", []byte("v"))
				time.Sleep(50 * time.Microsecond)
			}
		}()
	}
	wg.Wait()
}

// Close ends the memory guard goroutine.
func TestCloseStopsMemoryGuard(t *testing.T) {
	before := runtime.NumGoroutine()
	hm, err := New(Options{Type: Memory, MemoryGuard: true, MemoryGuardTime: time.Millisecond, MaxMemorySize: 1 << 40})
	if err != nil {
		t.Fatal(err)
	}
	if err := hm.Close(); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for runtime.NumGoroutine() > before && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if after := runtime.NumGoroutine(); after > before {
		t.Errorf("goroutines: %d before, %d after Close", before, after)
	}
}

// A key whose value moved back to memory is scanned once, with the memory value,
// not a second time with the older copy that is still on disk.
func TestHybridScanSkipsOlderDiskCopy(t *testing.T) {
	hm, err := New(Options{Type: Hybrid, DBType: LevelDB, Path: t.TempDir(), Cleanup: true, MemoryExpirationTime: time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = hm.Close() }()
	hm.forceDisk.Store(true)
	if err := hm.Set("k", []byte("old")); err != nil {
		t.Fatal(err)
	}
	if err := hm.Set("loaded", []byte("from-disk")); err != nil {
		t.Fatal(err)
	}
	hm.forceDisk.Store(false)
	if err := hm.Set("k", []byte("new")); err != nil {
		t.Fatal(err)
	}
	// loads the key into memory, its disk copy stays
	if _, ok := hm.Get("loaded"); !ok {
		t.Fatal("loaded not found")
	}

	got := map[string][]string{}
	hm.Scan(func(k, v []byte) error {
		got[string(k)] = append(got[string(k)], string(v))
		return nil
	})
	if len(got["k"]) != 1 || got["k"][0] != "new" {
		t.Errorf("k scanned as %q, want [new]", got["k"])
	}
	if len(got["loaded"]) != 1 {
		t.Errorf("loaded scanned %d times, want once", len(got["loaded"]))
	}
}

// A handler that stops the scan in memory stops it, the disk is not scanned after it.
func TestHybridScanStopsOnHandlerError(t *testing.T) {
	hm, err := New(Options{Type: Hybrid, DBType: LevelDB, Path: t.TempDir(), Cleanup: true, MemoryExpirationTime: time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = hm.Close() }()
	hm.forceDisk.Store(true)
	if err := hm.Set("on-disk", []byte("v")); err != nil {
		t.Fatal(err)
	}
	hm.forceDisk.Store(false)
	if err := hm.Set("in-memory", []byte("v")); err != nil {
		t.Fatal(err)
	}
	calls := 0
	hm.Scan(func(k, v []byte) error {
		calls++
		return errStopScan
	})
	if calls != 1 {
		t.Errorf("handler called %d times after it asked to stop, want 1", calls)
	}
}

var errStopScan = errors.New("stop")
