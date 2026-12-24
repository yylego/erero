// Package erero creates, wraps and joins errors. Each function logs failures once at ERROR.
// Without a cause to report, Ero, WithMessage, WithMessagef, Wro, Wrap, Wrapf and Join return `nil` and log nothing.
// With zap.AddCaller, the log points to the line that calls erero.
// Use the standard errors.Is and errors.As functions to inspect the chain.
//
// erero 用于创建、包装和合并错误。每次调用返回非空错误时，记录一条 ERROR 日志。
// Ero、WithMessage、WithMessagef、Wro、Wrap、Wrapf 和 Join 没有收到错误时返回 `nil`，不记录日志。
// 启用 zap.AddCaller 后，日志指向调用 erero 的那一行。
// 用标准库的 errors.Is 和 errors.As 检查错误链。
package erero

import (
	stderrors "errors"
	"fmt"

	"github.com/pkg/errors"
	"github.com/yylego/zaplog"
	"go.uber.org/zap"
)

// Ero logs err and returns it unchanged.
// Ero 记录错误并原样返回
func Ero(err error) error {
	if err != nil {
		zaplog.LOGS.Skip1.Error("erero.Ero", zap.Error(err))
	}
	return err
}

// New turns a message into a failure with a stack trace and logs it.
// New 用消息生成带堆栈的错误并记录它
func New(message string) error {
	err := errors.New(message)
	zaplog.LOGS.Skip1.Error("erero.New", zap.Error(err))
	return err
}

// Errorf uses fmt.Errorf, adds a stack trace and logs the result. Each %w wraps its argument.
// The log shows the stack of this line. Use Wrap to also show the stack that the cause carries.
//
// Errorf 用 fmt.Errorf 构造错误，附上堆栈并记录日志。每个 %w 对应的错误都保留在错误链中。
// 日志里是调用这一行的堆栈。要同时打印原始错误自带的堆栈，用 Wrap。
func Errorf(format string, args ...any) error {
	err := errors.WithStack(fmt.Errorf(format, args...))
	zaplog.LOGS.Skip1.Error("erero.Errorf", zap.Error(err))
	return err
}

// WithMessage adds context and logs the result without adding a stack trace.
// WithMessage 给错误补充上下文并记录日志，不额外采集堆栈。
func WithMessage(err error, message string) error {
	err = errors.WithMessage(err, message)
	if err != nil {
		zaplog.LOGS.Skip1.Error("erero.WithMessage", zap.Error(err))
	}
	return err
}

// WithMessagef adds formatted context and logs the result without adding a stack trace.
// WithMessagef 给错误补充格式化的上下文并记录日志，不额外采集堆栈。
func WithMessagef(err error, format string, args ...any) error {
	err = errors.WithMessagef(err, format, args...)
	if err != nil {
		zaplog.LOGS.Skip1.Error("erero.WithMessagef", zap.Error(err))
	}
	return err
}

// Wro has the same effect as WithMessage(err, "wrong").
// Wro 给错误加上消息 "wrong" 并记录它，是 WithMessage 的简写
func Wro(err error) error {
	err = errors.WithMessage(err, "wrong")
	if err != nil {
		zaplog.LOGS.Skip1.Error("erero.Wro", zap.Error(err))
	}
	return err
}

// Wrap adds context and a stack trace, then logs the result.
// Wrap 给错误补充上下文和堆栈并记录日志。
func Wrap(err error, message string) error {
	err = errors.Wrap(err, message)
	if err != nil {
		zaplog.LOGS.Skip1.Error("erero.Wrap", zap.Error(err))
	}
	return err
}

// Wrapf adds formatted context and a stack trace, then logs the result.
// Wrapf 给错误补充格式化的上下文和堆栈并记录日志。
func Wrapf(err error, format string, args ...any) error {
	err = errors.Wrapf(err, format, args...)
	if err != nil {
		zaplog.LOGS.Skip1.Error("erero.Wrapf", zap.Error(err))
	}
	return err
}

// Join uses errors.Join and logs the combined result once if it contains errors. Pass a slice as Join(errs...).
// The log shows the messages without stack traces.
//
// Join 用标准库 errors.Join 合并错误，有错误时只记录一次。传切片时写 Join(errs...)。
// 日志里只有各个错误的消息，不带堆栈。
func Join(errs ...error) error {
	err := stderrors.Join(errs...)
	if err != nil {
		zaplog.LOGS.Skip1.Error("erero.Join", zap.Error(err))
	}
	return err
}
