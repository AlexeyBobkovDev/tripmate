package main

import (
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestRun(t *testing.T) {
	originalLocal := time.Local
	t.Cleanup(func() { time.Local = originalLocal })

	t.Run("invalid time zone panics", func(t *testing.T) {
		t.Setenv("TIME_ZONE", "Mars/Olympus")

		require.Panics(t, func() {
			_ = run()
		})
	})

	t.Run("application initialization failure is returned", func(t *testing.T) {
		t.Setenv("TIME_ZONE", "UTC")
		t.Setenv("LOGGER_LEVEL", "not-a-level")
		t.Setenv("LOGGER_FOLDER", t.TempDir())

		err := run()

		require.Error(t, err)
		require.ErrorContains(t, err, "initialize the application")
	})
}

func TestMain_LogsAndExitsOnRunError(t *testing.T) {
	if os.Getenv("TRIPMATE_TEST_MAIN") == "1" {
		main()
		return
	}

	cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=TestMain_LogsAndExitsOnRunError")
	cmd.Env = append(
		os.Environ(),
		"TRIPMATE_TEST_MAIN=1",
		"TIME_ZONE=UTC",
		"LOGGER_LEVEL=not-a-level",
		"LOGGER_FOLDER="+t.TempDir(),
	)

	output, err := cmd.CombinedOutput()

	var exitErr *exec.ExitError
	require.ErrorAs(t, err, &exitErr)
	require.Equal(t, 1, exitErr.ExitCode())
	require.Contains(t, string(output), "application failed")
}
