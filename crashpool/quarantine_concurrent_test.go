package crashpool

import (
	"path/filepath"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestQuarantine_ConcurrentSave runs many Saves at once: a shared
// quarantine is saved per indexed file across parallel re-indexes, so
// the unique temp-file name must keep concurrent writes from
// clobbering each other and leave a final file that decodes cleanly.
func TestQuarantine_ConcurrentSave(t *testing.T) {
	path := filepath.Join(t.TempDir(), "q.json")
	q := LoadQuarantine(path)
	q.Add("bad.go", "SIGSEGV", 123)

	var wg sync.WaitGroup
	for range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			require.NoError(t, q.Save())
		}()
	}
	wg.Wait()

	reloaded := LoadQuarantine(path)
	require.Equal(t, 1, reloaded.Len())
	require.True(t, reloaded.IsQuarantined("bad.go", 123))
}
