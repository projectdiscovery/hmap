package cache

import "time"

type Item struct {
	Object     interface{}
	Expiration int64
	// ttl is the duration the item was stored with, so a read slides its
	// expiration by that duration; zero means the expiration doesn't slide
	ttl time.Duration
}

func (item Item) Expired() bool {
	if item.Expiration == 0 {
		return false
	}
	return time.Now().UnixNano() > item.Expiration
}
