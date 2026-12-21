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

// loggerContextKey is an unexported context key type, so it cannot collide with
// keys defined in other packages.
type loggerContextKey struct{}

var key = loggerContextKey{}

// Logger writes structured logs to stdout and to a timestamped file in the
// configured folder.
type Logger struct {
	*zap.Logger
	file *os.File
}

// Close flushes the logger and closes its log file. It is safe to call on a nil
// Logger. It returns the joined sync and file-close errors, if any.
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

// ToContext returns a copy of ctx carrying log for later retrieval with
// FromContext.
func ToContext(ctx context.Context, log *Logger) context.Context {
	return context.WithValue(
		ctx,
		key,
		log,
	)
}

// FromContext returns the Logger stored in ctx by ToContext. It panics when ctx
// carries no Logger.
func FromContext(ctx context.Context) *Logger {
	log, ok := ctx.Value(key).(*Logger)
	if !ok {
		panic("failed to get the Logger from the context")
	}
	return log
}

// NewLogger builds a development-style zap logger that writes to stdout and to
// a new timestamped log file in config.Folder, creating the folder if needed.
// The caller must Close the returned logger to release the file.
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
