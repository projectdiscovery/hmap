package hybrid

import (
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
