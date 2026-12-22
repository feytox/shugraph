package service

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRunLockTryLockAndUnlock(t *testing.T) {
	var lock RunLock

	unlock, ok := lock.TryLock()
	require.True(t, ok)

	_, ok = lock.TryLock()
	assert.False(t, ok)

	unlock()

	unlock2, ok := lock.TryLock()
	require.True(t, ok)

	// Calling the first unlock again must not release the second holder's lock.
	unlock()

	_, ok = lock.TryLock()
	assert.False(t, ok)

	unlock2()

	unlock3, ok := lock.TryLock()
	require.True(t, ok)
	unlock3()
}

func TestRunLockConcurrentTryLock(t *testing.T) {
	var (
		lock     RunLock
		acquired atomic.Int32
		wg       sync.WaitGroup
	)

	start := make(chan struct{})
	release := make(chan struct{})

	for range 16 {
		wg.Go(func() {
			<-start

			unlock, ok := lock.TryLock()
			if !ok {
				return
			}

			acquired.Add(1)
			<-release
			unlock()
		})
	}

	close(start)

	require.Eventually(t, func() bool {
		return acquired.Load() == 1
	}, 5*time.Second, time.Millisecond)

	close(release)
	wg.Wait()

	assert.Equal(t, int32(1), acquired.Load())

	unlock, ok := lock.TryLock()
	require.True(t, ok)
	unlock()
}
