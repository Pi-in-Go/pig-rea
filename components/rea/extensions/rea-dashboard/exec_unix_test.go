//go:build unix

package readashboard

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestExecREAKillsProcessGroupOnTimeout(t *testing.T) {
	pidFile := filepath.Join(t.TempDir(), "child.pid")
	// Spawn a background grandchild sleep and wait; on cancellation the whole process group must die.
	srv := scriptServer(t, `sleep 30 & echo $! > "`+pidFile+`"; wait`)
	ctx, cancel := context.WithTimeout(t.Context(), 300*time.Millisecond)
	defer cancel()
	_, _, err := execREA(ctx, srv, []string{"doctor"}, 1024)
	if err == nil {
		t.Fatal("expected error on cancellation")
	}
	raw, rerr := os.ReadFile(pidFile)
	if rerr != nil {
		t.Skip("child did not write pid before cancel")
	}
	pid, perr := strconv.Atoi(strings.TrimSpace(string(raw)))
	if perr != nil || pid <= 0 {
		t.Fatalf("bad child pid %q", string(raw))
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if err := syscall.Kill(pid, 0); err != nil {
			return // grandchild is gone
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatalf("grandchild pid %d survived process-group kill", pid)
}
