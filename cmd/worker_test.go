package cmd

import (
	"testing"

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
