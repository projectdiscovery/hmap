package cache

import (
	"testing"
	"time"
)

// Get refreshes the expiration of an item, so an item that keeps being read
// must not expire after the default expiration measured from its insertion.
func TestGetRefreshesExpiration(t *testing.T) {
	c := New(500*time.Millisecond, 0)
	c.Set("k", []byte("v"))
	for i := 0; i < 5; i++ {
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

// A cache without a default expiration must keep items readable, including
// items stored with their own expiration.
func TestGetWithoutDefaultExpiration(t *testing.T) {
	c := New(0, 0)
	c.SetWithExpiration("k", []byte("v"), time.Minute)
	for i := 0; i < 3; i++ {
		if _, ok := c.Get("k"); !ok {
			t.Fatalf("item disappeared on read %d in a cache without expiration", i)
		}
	}
}

// A read must not shorten an item's own expiration to the default one.
func TestGetKeepsLongerItemExpiration(t *testing.T) {
	c := New(100*time.Millisecond, 0)
	c.SetWithExpiration("k", []byte("v"), time.Hour)
	if _, ok := c.Get("k"); !ok {
		t.Fatal("item missing right after SetWithExpiration")
	}
	time.Sleep(250 * time.Millisecond)
	if _, ok := c.Get("k"); !ok {
		t.Fatal("read shortened the item's own expiration to the default one")
	}
}

// A read must not lengthen an item's own expiration to the default one.
func TestGetKeepsShorterItemExpiration(t *testing.T) {
	c := New(time.Hour, 0)
	c.SetWithExpiration("k", []byte("v"), 100*time.Millisecond)
	if _, ok := c.Get("k"); !ok {
		t.Fatal("item missing right after SetWithExpiration")
	}
	time.Sleep(250 * time.Millisecond)
	if _, ok := c.Get("k"); ok {
		t.Fatal("read lengthened the item's own expiration to the default one")
	}
}
