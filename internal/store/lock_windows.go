//go:build windows

package store

import (
	"os"
	"syscall"
	"unsafe"
)

const lockfileExclusiveLock = 0x00000002

var (
	kernel32         = syscall.NewLazyDLL("kernel32.dll")
	procLockFileEx   = kernel32.NewProc("LockFileEx")
	procUnlockFileEx = kernel32.NewProc("UnlockFileEx")
)

// fileLock is an exclusive lock backed by LockFileEx.
type fileLock struct {
	f  *os.File
	ol syscall.Overlapped
}

func acquireLock(path string) (*fileLock, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	l := &fileLock{f: f}
	// Lock the first byte; blocking (without LOCKFILE_FAIL_IMMEDIATELY) waits for other processes.
	r1, _, callErr := procLockFileEx.Call(f.Fd(), uintptr(lockfileExclusiveLock), 0, 1, 0, uintptr(unsafe.Pointer(&l.ol)))
	if r1 == 0 {
		_ = f.Close()
		if callErr == nil {
			callErr = syscall.EINVAL
		}
		return nil, callErr
	}
	return l, nil
}

func (l *fileLock) release() {
	if l == nil || l.f == nil {
		return
	}
	_, _, _ = procUnlockFileEx.Call(l.f.Fd(), 0, 1, 0, uintptr(unsafe.Pointer(&l.ol)))
	_ = l.f.Close()
	l.f = nil
}
