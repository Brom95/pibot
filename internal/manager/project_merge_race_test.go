package manager

import (
	"fmt"
	"path/filepath"
	"sync"
	"testing"
)

// TestMergedProjectDirsDoesNotReadTheOverlayWhileAnotherGoroutineBindsAChat is the
// regression test for a crash-shaped bug: Merge walked the per-chat overlay without
// holding the lock that every writer of that overlay holds. A run binding its project
// directory (setDirOverlay, captureSession, SetRegistered — all under stateMu) and a
// chat opening the project menu (MergedProjectDirs -> Merge, reading the same map
// unlocked) are a concurrent map read and map write, which is a Go runtime fatal
// error: the daemon dies rather than answering wrongly.
//
// It is written as a loop of the two real paths rather than a single interleaving
// because the bug is a missing lock: any ordering that lands in the wrong window
// proves it, and a test that only proves the window it arranged itself would be a
// test of its own scheduling.
func TestMergedProjectDirsDoesNotReadTheOverlayWhileAnotherGoroutineBindsAChat(t *testing.T) {
	m := NewManager("", nil, "", 8)
	m.SetStateFile(filepath.Join(t.TempDir(), "pibot-state.json"))

	var wg sync.WaitGroup
	for i := 0; i < 400; i++ {
		wg.Add(2)
		go func(i int) {
			defer wg.Done()
			m.setDirOverlay(int64(i%8), fmt.Sprintf("/tmp/pibot-project-%d", i%3))
		}(i)
		go func() {
			defer wg.Done()
			_ = m.MergedProjectDirs()
		}()
	}
	wg.Wait()
}
