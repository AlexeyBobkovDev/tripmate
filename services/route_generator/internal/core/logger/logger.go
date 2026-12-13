package core_logger

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type loggerContextKey struct{}

var key = loggerContextKey{}

// Logger is a zap logger that also owns the file it writes to.
type Logger struct {
	*zap.Logger
	file *os.File
}

// Close flushes the logger and closes its log file. It returns a nil error for a
// nil receiver and joins any sync and close errors.
func (logger *Logger) Close() error {
	if logger == nil {
		return nil
	}

	var (
		syncErr      error
		closeFileErr error
	)
	if err := logger.Sync(); err != nil {
		if !errors.Is(err, syscall.EINVAL) {
			syncErr = err
		}
	}

	if logger.file != nil {
		closeFileErr = logger.file.Close()
	}

	return errors.Join(syncErr, closeFileErr)
}

// ToContext returns a copy of ctx carrying log, later retrieved with
// FromContext.
func ToContext(ctx context.Context, log *Logger) context.Context {
	return context.WithValue(
		ctx,
		key,
		log,
	)
}

// FromContext returns the Logger stored in ctx and panics when none is present.
func FromContext(ctx context.Context) *Logger {
	log, ok := ctx.Value(key).(*Logger)
	if !ok {
		panic("failed to get the Logger from the context")
	}
	return log
}

// NewLogger builds a Logger writing to stdout and to a timestamped file in
// config.Folder, creating the folder if needed.
func NewLogger(config Config) (zapLogger *Logger, err error) {
	zapLvl := zap.NewAtomicLevel()
	if err = zapLvl.UnmarshalText([]byte(config.Level)); err != nil {
		return nil, fmt.Errorf("parse log level %q: %w", config.Level, err)
	}

	folder, err := filepath.Abs(config.Folder)
	if err != nil {
		return nil, fmt.Errorf("resolve log folder: %w", err)
	}
	if err = os.MkdirAll(folder, 0o750); err != nil {
		return nil, fmt.Errorf("create log folder %q: %w", config.Folder, err)
	}

	timeStamp := time.Now().UTC().Format("2006-01-02T15-04-05.000000")
	logFilePath := fmt.Sprintf("%s.log", timeStamp)

	root, err := os.OpenRoot(folder)
	if err != nil {
		return nil, fmt.Errorf("open log folder %q: %w", folder, err)
	}
	defer func() {
		if errRootClose := root.Close(); errRootClose != nil {
			err = errors.Join(
				err,
				fmt.Errorf("close log folder %q: %w", folder, errRootClose),
			)
		}
		if err != nil && zapLogger != nil && zapLogger.file != nil {
			if errCloseFile := zapLogger.file.Close(); errCloseFile != nil {
				err = errors.Join(
					err,
					fmt.Errorf("close log file %q: %w", logFilePath, errCloseFile),
				)
			}
			zapLogger = nil
		}
	}()
	file, err := root.OpenFile(
		logFilePath,
		os.O_CREATE|os.O_APPEND|os.O_WRONLY,
		0o600,
	)
	if err != nil {
		return nil, fmt.Errorf("create log file %q: %w", logFilePath, err)
	}

	cfg := zap.NewDevelopmentEncoderConfig()
	cfg.EncodeTime = zapcore.TimeEncoderOfLayout("2006-01-02T15:04:05.000000")

	zapEncoder := zapcore.NewConsoleEncoder(cfg)

	core := zapcore.NewTee(
		zapcore.NewCore(zapEncoder, zapcore.AddSync(os.Stdout), zapLvl),
		zapcore.NewCore(zapEncoder, zapcore.AddSync(file), zapLvl),
	)

	zapLog := zap.New(core, zap.AddCaller())

	return &Logger{
		Logger: zapLog,
		file:   file,
	}, nil
}
