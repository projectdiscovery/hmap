package cache

import (
	"testing"
	"time"
)

// Get refreshes the expiration of an item, so an item that keeps being read
// must not expire after the default expiration measured from its insertion.
func TestGetRefreshesExpiration(t *testing.T) {
	c := New(300*time.Millisecond, 0)
	c.Set("k", []byte("v"))
	for i := 0; i < 4; i++ {
		time.Sleep(150 * time.Millisecond)
		if _, ok := c.Get("k"); !ok {
			t.Fatalf("item expired at iteration %d although it was read repeatedly", i)
		}
	}
}

// An item stored without expiration must stay non-expiring after being read.
func TestGetKeepsNonExpiringItem(t *testing.T) {
	c := New(100*time.Millisecond, 0)
	c.SetWithExpiration("k", []byte("v"), NoExpiration)
	if _, ok := c.Get("k"); !ok {
		t.Fatal("item missing right after SetWithExpiration")
	}
	time.Sleep(250 * time.Millisecond)
	if _, ok := c.Get("k"); !ok {
		t.Fatal("non-expiring item expired after being read")
	}
}

// A cache without a default expiration must keep items readable.
func TestGetWithoutDefaultExpiration(t *testing.T) {
	c := New(0, 0)
	c.Set("k", []byte("v"))
	for i := 0; i < 3; i++ {
		if _, ok := c.Get("k"); !ok {
			t.Fatalf("item disappeared on read %d in a cache without expiration", i)
		}
	}
}
