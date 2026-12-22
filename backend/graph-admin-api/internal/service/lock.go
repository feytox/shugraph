package service

import "sync"

// RunLock provides non-blocking mutual exclusion between scenario playback
// and data cleanup operations. Its zero value is unlocked and ready to use.
type RunLock struct {
	mu     sync.Mutex
	locked bool
}

func (l *RunLock) TryLock() (func(), bool) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.locked {
		return nil, false
	}

	l.locked = true

	var once sync.Once

	return func() {
		once.Do(func() {
			l.mu.Lock()
			l.locked = false
			l.mu.Unlock()
		})
	}, true
}
