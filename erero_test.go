package erero_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"testing"

	"github.com/pkg/errors"
	"github.com/stretchr/testify/require"
	"github.com/yylego/erero"
	"github.com/yylego/zaplog"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

// observeLogs captures the logs erero writes, and puts the logs back once the test ends
// observeLogs 在测试期间捕获 erero 写出的日志
func observeLogs(t *testing.T) *observer.ObservedLogs {
	core, logs := observer.New(zapcore.DebugLevel)
	saved := zaplog.LOGS
	zaplog.LOGS = zaplog.NewSkipLogs(zap.New(core, zap.AddCaller()))
	t.Cleanup(func() { zaplog.LOGS = saved })
	return logs
}

// requireLogs checks the captured ERROR logs have these messages, each one pointing at this test file
// requireLogs 检查捕获的 ERROR 日志依次是这些标题，并且每条都指向本测试文件
func requireLogs(t *testing.T, logs *observer.ObservedLogs, messages ...string) {
	_, path, _, ok := runtime.Caller(0)
	require.True(t, ok)

	entries := logs.TakeAll()
	require.Len(t, entries, len(messages))
	for idx, item := range entries {
		require.Equal(t, zapcore.ErrorLevel, item.Level)
		require.Equal(t, messages[idx], item.Message)
		require.Equal(t, path, item.Caller.File)
	}
}

// statMissing stats a file that is not there, giving a genuine error
// statMissing 查看一个不存在的文件，得到一个真实的错误
func statMissing(t *testing.T) error {
	_, err := os.Stat(filepath.Join(t.TempDir(), "missing.txt"))
	return err
}

func TestEro(t *testing.T) {
	logs := observeLogs(t)

	cause := statMissing(t)
	require.Same(t, cause, erero.Ero(cause))
	require.NoError(t, erero.Ero(nil))
	requireLogs(t, logs, "erero.Ero")
}

func TestNew(t *testing.T) {
	logs := observeLogs(t)

	require.EqualError(t, erero.New("wrong"), "wrong")
	require.EqualError(t, erero.Errorf("wrong code=%d", 3), "wrong code=3")
	requireLogs(t, logs, "erero.New", "erero.Errorf")
}

func TestErrorf(t *testing.T) {
	logs := observeLogs(t)

	_, cause := os.Stat(filepath.Join(t.TempDir(), "config.json"))
	require.ErrorIs(t, cause, fs.ErrNotExist)
	_, path, line, ok := runtime.Caller(0)
	err := erero.Errorf("read config: %w", cause)
	require.True(t, ok)
	require.EqualError(t, err, "read config: "+cause.Error())
	require.ErrorIs(t, err, cause)
	require.ErrorIs(t, err, fs.ErrNotExist)
	var stack interface {
		StackTrace() errors.StackTrace
	}
	require.ErrorAs(t, err, &stack)
	require.NotEmpty(t, stack.StackTrace())

	entries := logs.TakeAll()
	require.Len(t, entries, 1)
	require.Equal(t, zapcore.ErrorLevel, entries[0].Level)
	require.Equal(t, path, entries[0].Caller.File)
	require.Equal(t, line+1, entries[0].Caller.Line)
	require.Equal(t, err.Error(), entries[0].ContextMap()["error"])

	_, parseCause := strconv.Atoi("ten")
	require.ErrorIs(t, parseCause, strconv.ErrSyntax)
	err = erero.Errorf("config: %w, count: %w", cause, parseCause)
	require.EqualError(t, err, "config: "+cause.Error()+", count: "+parseCause.Error())
	require.ErrorIs(t, err, cause)
	require.ErrorIs(t, err, parseCause)
	requireLogs(t, logs, "erero.Errorf")
}

func TestWithMessage(t *testing.T) {
	logs := observeLogs(t)

	cause := statMissing(t)
	err := erero.WithMessage(cause, "read config")
	require.EqualError(t, err, "read config: "+cause.Error())
	require.ErrorIs(t, err, fs.ErrNotExist)

	require.EqualError(t, erero.WithMessagef(cause, "read %s", "config"), "read config: "+cause.Error())
	require.EqualError(t, erero.Wro(cause), "wrong: "+cause.Error())
	require.NoError(t, erero.WithMessage(nil, "read config"))
	requireLogs(t, logs, "erero.WithMessage", "erero.WithMessagef", "erero.Wro")
}

func TestWrap(t *testing.T) {
	logs := observeLogs(t)

	cause := statMissing(t)
	err := erero.Wrap(cause, "read config")
	require.EqualError(t, err, "read config: "+cause.Error())
	require.ErrorIs(t, err, fs.ErrNotExist)

	require.EqualError(t, erero.Wrapf(cause, "read %s", "config"), "read config: "+cause.Error())
	require.NoError(t, erero.Wrap(nil, "read config"))
	requireLogs(t, logs, "erero.Wrap", "erero.Wrapf")
}

func TestJoin(t *testing.T) {
	logs := observeLogs(t)

	cause := statMissing(t)
	require.ErrorIs(t, erero.Join(nil, cause), fs.ErrNotExist)
	require.ErrorIs(t, erero.Join([]error{cause, nil}...), fs.ErrNotExist)
	require.NoError(t, erero.Join(nil, nil))
	requireLogs(t, logs, "erero.Join", "erero.Join")
}
