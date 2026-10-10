//go:build windows

package resourcegov

import (
	"context"
	"testing"
	"time"
)

// TestNativeProcessHandleClosesOnlyAfterReap verifies the Windows-specific
// long-running Agent resource budget: every completed child releases the
// extra OpenProcess handle used for CPU/RAM sampling and owned termination.
func TestNativeProcessHandleClosesOnlyAfterReap(t *testing.T) {
	registry := newTestRegistry(t, Options{GlobalLimit: 1, PerProjectLimit: 1,
		QueueLimit: 0, StopGrace: 200 * time.Millisecond}, nil)
	child := startChild(t, registry, "resource.windows.handle-release")
	registry.mu.Lock()
	item := registry.entries[child.ResourceID]
	sampled := item.process
	registry.mu.Unlock()
	if sampled == nil {
		t.Fatal("native OS subprocess sampling handle was not acquired")
	}
	sampled.mu.Lock()
	open := sampled.handle
	sampled.mu.Unlock()
	if open == 0 {
		t.Fatal("owned Windows native process handle must be open while child runs")
	}
	if _, err := registry.Cancel(context.Background(), child.ResourceID); err != nil {
		t.Fatalf("cancel owned real Windows subprocess: %v", err)
	}
	waitFor(t, 4*time.Second, func() bool {
		return registry.Budget().GlobalInUse == 0
	}, "real child command.Wait must confirm exit and release capacity")
	sampled.mu.Lock()
	closed := sampled.handle
	sampled.mu.Unlock()
	if closed != 0 {
		t.Fatal("extra Windows OpenProcess handle leaked after command.Wait")
	}
	// Repeating cleanup must not double-close an already returned kernel handle.
	sampled.close()
	if resources := registry.Reap(context.Background()); len(resources) != 1 {
		t.Fatalf("exactly one exited owned process should be reaped: %+v", resources)
	}
}
