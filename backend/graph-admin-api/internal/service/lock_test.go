package service

import (
	"testing"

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
