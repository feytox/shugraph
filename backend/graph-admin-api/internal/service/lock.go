package service

import (
	"sync"
	"sync/atomic"
)

// RunLock provides non-blocking mutual exclusion between scenario playback
// and data cleanup operations. Its zero value is unlocked and ready to use.
type RunLock struct {
	locked atomic.Bool
}

func (l *RunLock) TryLock() (func(), bool) {
	if !l.locked.CompareAndSwap(false, true) {
		return nil, false
	}

	var once sync.Once

	return func() {
		once.Do(func() {
			l.locked.Store(false)
		})
	}, true
}
