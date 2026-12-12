package core_logger

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func dirSingleFile(t *testing.T, folder string) string {
	t.Helper()

	entries, err := os.ReadDir(folder)
	require.NoError(t, err)
	require.Len(t, entries, 1)

	return entries[0].Name()
}

func TestNewLogger(t *testing.T) {
	t.Run("invalid level fails", func(t *testing.T) {
		logger, err := NewLogger(Config{Level: "not-a-level", Folder: t.TempDir()})

		require.Error(t, err)
		require.Nil(t, logger)
	})

	t.Run("unwritable folder fails", func(t *testing.T) {
		folder := filepath.Join(t.TempDir(), "file-instead-of-dir")
		require.NoError(t, os.WriteFile(folder, []byte("x"), 0o644))

		logger, err := NewLogger(Config{Level: "DEBUG", Folder: folder})

		require.Error(t, err)
		require.Nil(t, logger)
	})

	t.Run("relative folder with a removed working directory fails", func(t *testing.T) {
		dir := t.TempDir()
		t.Chdir(dir)
		require.NoError(t, os.RemoveAll(dir))

		logger, err := NewLogger(Config{Level: "DEBUG", Folder: "logs"})

		require.Error(t, err)
		require.Nil(t, logger)
		require.ErrorContains(t, err, "resolve log folder")
	})

	t.Run("unreadable folder fails to open", func(t *testing.T) {
		if os.Geteuid() == 0 {
			t.Skip("root can open directories without read permission")
		}

		folder := t.TempDir()
		require.NoError(t, os.Chmod(folder, 0o300))
		t.Cleanup(func() { _ = os.Chmod(folder, 0o700) })

		logger, err := NewLogger(Config{Level: "DEBUG", Folder: folder})

		require.Error(t, err)
		require.Nil(t, logger)
		require.ErrorContains(t, err, "open log folder")
	})

	t.Run("file creation failure is returned", func(t *testing.T) {
		if os.Geteuid() == 0 {
			t.Skip("root can write into read-only directories")
		}

		folder := t.TempDir()
		require.NoError(t, os.Chmod(folder, 0o500))
		t.Cleanup(func() { _ = os.Chmod(folder, 0o700) })

		logger, err := NewLogger(Config{Level: "DEBUG", Folder: folder})

		require.Error(t, err)
		require.Nil(t, logger)
		require.ErrorContains(t, err, "create log file")
	})

	t.Run("creates log file and writes to it", func(t *testing.T) {
		folder := t.TempDir()

		logger, err := NewLogger(Config{Level: "DEBUG", Folder: folder})
		require.NoError(t, err)
		require.NotNil(t, logger)

		logger.Info("hello from the test")
		require.NoError(t, logger.Close())

		entries, err := os.ReadDir(folder)
		require.NoError(t, err)
		require.Len(t, entries, 1, "exactly one log file must be created")
		require.True(t, strings.HasSuffix(entries[0].Name(), ".log"))

		data, err := os.ReadFile(filepath.Join(folder, entries[0].Name()))
		require.NoError(t, err)
		require.Contains(t, string(data), "hello from the test")
	})

	t.Run("level filters entries", func(t *testing.T) {
		folder := t.TempDir()

		logger, err := NewLogger(Config{Level: "WARN", Folder: folder})
		require.NoError(t, err)

		logger.Debug("too verbose")
		logger.Warn("kept")
		require.NoError(t, logger.Close())

		data, err := os.ReadFile(filepath.Join(folder, dirSingleFile(t, folder)))
		require.NoError(t, err)
		require.NotContains(t, string(data), "too verbose")
		require.Contains(t, string(data), "kept")
	})
}

// NewLogger opens the log folder with os.OpenRoot but never closes that root
// handle: Logger.Close only closes the log file. The directory descriptor is
// released only when the garbage collector runs the os.File finalizer.
func TestNewLogger_ClosesTheRootDirectory(t *testing.T) {
	const fdDir = "/proc/self/fd"
	if _, err := os.Stat(fdDir); err != nil {
		t.Skip("counting file descriptors requires /proc")
	}

	// Keep the finalizers from hiding the leak while the test measures it.
	gcPercent := debug.SetGCPercent(-1)
	t.Cleanup(func() { debug.SetGCPercent(gcPercent) })

	countFDs := func() int {
		entries, err := os.ReadDir(fdDir)
		require.NoError(t, err)
		return len(entries)
	}

	before := countFDs()
	for range 5 {
		logger, err := NewLogger(Config{Level: "DEBUG", Folder: t.TempDir()})
		require.NoError(t, err)
		require.NoError(t, logger.Close())
	}

	require.LessOrEqual(
		t,
		countFDs(),
		before,
		"closing the logger must also release the root directory descriptor",
	)
}

func TestClose(t *testing.T) {
	t.Run("nil logger is a no-op", func(t *testing.T) {
		var logger *Logger
		require.NoError(t, logger.Close())
	})

	t.Run("double close does not panic", func(t *testing.T) {
		logger, err := NewLogger(Config{Level: "DEBUG", Folder: t.TempDir()})
		require.NoError(t, err)

		require.NoError(t, logger.Close())
		require.NotPanics(t, func() {
			_ = logger.Close()
		})
	})

	t.Run("sync errors are returned", func(t *testing.T) {
		syncErr := errors.New("sync failed")
		core := zapcore.NewCore(
			zapcore.NewConsoleEncoder(zap.NewDevelopmentEncoderConfig()),
			zapcore.AddSync(failingSyncer{err: syncErr}),
			zap.DebugLevel,
		)
		logger := &Logger{Logger: zap.New(core)}

		err := logger.Close()

		require.ErrorIs(t, err, syncErr)
	})
}

type failingSyncer struct {
	err error
}

func (s failingSyncer) Write(p []byte) (int, error) {
	return len(p), nil
}

func (s failingSyncer) Sync() error {
	return s.err
}

func TestContextRoundtrip(t *testing.T) {
	t.Run("same logger comes back", func(t *testing.T) {
		logger, err := NewLogger(Config{Level: "DEBUG", Folder: t.TempDir()})
		require.NoError(t, err)
		defer func() { _ = logger.Close() }()

		ctx := ToContext(context.Background(), logger)

		require.Same(t, logger, FromContext(ctx))
	})

	t.Run("panics without a logger", func(t *testing.T) {
		require.Panics(t, func() {
			FromContext(context.Background())
		})
	})

	t.Run("panics with a wrong value type", func(t *testing.T) {
		ctx := context.WithValue(context.Background(), key, "not a logger")

		require.Panics(t, func() {
			FromContext(ctx)
		})
	})
}

func TestNewConfig(t *testing.T) {
	t.Run("reads level and folder from the environment", func(t *testing.T) {
		t.Setenv("LOGGER_LEVEL", "INFO")
		t.Setenv("LOGGER_FOLDER", t.TempDir())

		config, err := NewConfig()

		require.NoError(t, err)
		require.Equal(t, "INFO", config.Level)
		require.NotEmpty(t, config.Folder)
	})

	t.Run("level defaults to DEBUG", func(t *testing.T) {
		t.Setenv("LOGGER_FOLDER", t.TempDir())
		require.NoError(t, os.Unsetenv("LOGGER_LEVEL"))

		config, err := NewConfig()

		require.NoError(t, err)
		require.Equal(t, "DEBUG", config.Level)
	})

	t.Run("missing folder fails", func(t *testing.T) {
		require.NoError(t, os.Unsetenv("LOGGER_FOLDER"))
		require.NoError(t, os.Unsetenv("LOGGER_LEVEL"))

		_, err := NewConfig()

		require.Error(t, err)
	})
}

func TestNewConfigMust(t *testing.T) {
	t.Run("returns config when valid", func(t *testing.T) {
		folder := t.TempDir()
		t.Setenv("LOGGER_FOLDER", folder)
		t.Setenv("LOGGER_LEVEL", "WARN")

		config := NewConfigMust()

		require.Equal(t, "WARN", config.Level)
		require.Equal(t, folder, config.Folder)
	})

	t.Run("panics when invalid", func(t *testing.T) {
		require.NoError(t, os.Unsetenv("LOGGER_FOLDER"))

		require.Panics(t, func() {
			NewConfigMust()
		})
	})
}
