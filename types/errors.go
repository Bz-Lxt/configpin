package types

import "errors"

var (
	// ErrNotFound 表示目标 key 或版本不存在。
	ErrNotFound = errors.New("not found")
	// ErrInvalid 表示入参不合法。
	ErrInvalid = errors.New("invalid")
	// ErrCanceled 表示上下文已取消，写路径被中止。
	ErrCanceled = errors.New("canceled")
	// ErrConflict 表示版本冲突，例如钉住的版本号不存在。
	ErrConflict = errors.New("conflict")
	// ErrQuota 表示超出容量上限。
	ErrQuota = errors.New("quota")
	// ErrGone 表示资源已被回收。
	ErrGone = errors.New("gone")
)

// IsCanceled 判断错误是否由取消产生。
func IsCanceled(err error) bool { return err == ErrCanceled }
