package cmd

import (
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/pikoci/pikoci/worker"
	"github.com/pikoci/pikoci/worker/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWorkerConfig_TaskKillGrace(t *testing.T) {
	t.Run("defaults to the worker default", func(t *testing.T) {
		var cfg config.Config
		require.NoError(t, workerViper.Unmarshal(&cfg))
		assert.Equal(t, worker.DefaultTaskKillGrace.String(), cfg.TaskKillGrace)
	})
	t.Run("is read from TASK_KILL_GRACE", func(t *testing.T) {
		t.Setenv("TASK_KILL_GRACE", "9m")
		var cfg config.Config
		require.NoError(t, workerViper.Unmarshal(&cfg))
		assert.Equal(t, "9m", cfg.TaskKillGrace)
	})
}

func TestNewGRPCWorkers_CarryTaskKillGrace(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	workers := newGRPCWorkers(logger, nil, nil, "token", "localhost:8080", 2, "w", nil, false, 9*time.Minute)
	require.Len(t, workers, 2)
	for _, w := range workers {
		assert.Equal(t, 9*time.Minute, w.TaskKillGrace, w.Name)
	}
}
