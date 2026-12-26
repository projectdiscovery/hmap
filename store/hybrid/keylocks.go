package hybrid

import (
	"hash/maphash"
	"sync"
)

var keyLocksSeed = maphash.MakeSeed()

// keyLocks makes the steps on the memory and the disk map one operation per
// key. Keys share a fixed number of locks, so different keys rarely wait for
// each other.
type keyLocks [256]sync.Mutex

// lock locks key and returns the function that unlocks it.
func (locks *keyLocks) lock(key string) (unlock func()) {
	mu := &locks[maphash.String(keyLocksSeed, key)%uint64(len(locks))]
	mu.Lock()
	return mu.Unlock
}
