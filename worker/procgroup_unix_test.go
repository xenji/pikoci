//go:build unix

package worker

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/pikoci/pikoci/pikoci/runner"
	"github.com/pikoci/pikoci/pikoci/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

// A cancelled task must not leave its background processes running: one
// child that exits on SIGTERM, one that ignores it and needs SIGKILL.
func TestRunRunner_CancelKillsWholeProcessTree(t *testing.T) {
	grace := taskKillGrace
	taskKillGrace = time.Second
	t.Cleanup(func() { taskKillGrace = grace })

	ctrl := gomock.NewController(t)
	w, _ := newTestWorker(ctrl)
	cwd := t.TempDir()
	pidFile := filepath.Join(cwd, "pids")

	ru := runner.Runner{Name: "exec", Run: utils.RunCommand{Path: "$path", Args: []string{"$args"}}}
	rc := utils.RunnerCommand{
		Runner: "exec",
		Args: []string{"-c", `sleep 600 & echo $! >> pids
(trap '' TERM; exec sleep 600) & echo $! >> pids
echo started >> pids
wait`},
		Params: map[string]string{"path": "/bin/sh"},
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	finished := make(chan error, 1)
	go func() {
		_, _, err := w.runRunner(ctx, ru, cwd, rc, nil)
		finished <- err
	}()

	pids := waitForPids(t, pidFile)
	cancel()

	select {
	case err := <-finished:
		require.Error(t, err)
	case <-time.After(taskKillGrace + 5*time.Second):
		killPids(pids)
		t.Fatal("runRunner did not return after cancel")
	}

	for _, pid := range pids {
		assert.Eventually(t, func() bool { return !processAlive(pid) }, 5*time.Second, 50*time.Millisecond,
			"process %d of the cancelled task is still running", pid)
	}
	killPids(pids)
}

// waitForPids reads the pid file the task writes once both children run.
func waitForPids(t *testing.T, path string) []int {
	t.Helper()
	var pids []int
	require.Eventually(t, func() bool {
		data, err := os.ReadFile(path)
		if err != nil || !strings.Contains(string(data), "started") {
			return false
		}
		pids = nil
		for _, f := range strings.Fields(string(data)) {
			if pid, err := strconv.Atoi(f); err == nil {
				pids = append(pids, pid)
			}
		}
		return true
	}, 10*time.Second, 20*time.Millisecond)
	require.Len(t, pids, 2)
	return pids
}

// processAlive reports whether pid still runs. A zombie counts as gone: it
// waits only for its new parent to reap it.
func processAlive(pid int) bool {
	if syscall.Kill(pid, 0) != nil {
		return false
	}
	out, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if err != nil {
		return true // no procfs (macOS): signal 0 succeeding means alive
	}
	fields := strings.Fields(string(out))
	return len(fields) < 3 || fields[2] != "Z"
}

// killPids cleans up after a failing run so no sleep outlives the test.
func killPids(pids []int) {
	for _, pid := range pids {
		_ = syscall.Kill(pid, syscall.SIGKILL)
	}
}
