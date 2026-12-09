package hybrid

import (
	"sync"
	"time"
)

type memoryguard struct {
	Enabled  bool
	Interval time.Duration
	stop     chan bool
	stopOnce sync.Once
}

// Stop ends the guard goroutine. It is safe to call more than once.
func (mg *memoryguard) Stop() {
	mg.stopOnce.Do(func() { close(mg.stop) })
}

func (mg *memoryguard) Run(hm *HybridMap) {
	ticker := time.NewTicker(mg.Interval)
	for {
		select {
		case <-ticker.C:
			hm.TuneMemory()
		case <-mg.stop:
			ticker.Stop()
			return
		}
	}
}

func stopMemoryGuard(hm *HybridMap) {
	hm.memoryguard.Stop()
}

func runMemoryGuard(c *HybridMap, ci time.Duration) {
	mg := &memoryguard{
		Interval: ci,
		stop:     make(chan bool),
	}
	c.memoryguard = mg
	go mg.Run(c)
}
