//go:build windows

package setting

import (
	"os"
	"runtime"
	"syscall"
	"unsafe"
)

const lockFileExclusive = 0x00000002

var (
	kernel32         = syscall.NewLazyDLL("kernel32.dll")
	lockFileExProc   = kernel32.NewProc("LockFileEx")
	unlockFileExProc = kernel32.NewProc("UnlockFileEx")
)

func newPlatformLock(file *os.File, exclusive bool) (func() error, error) {
	if err := ensureLockByte(file); err != nil {
		return nil, err
	}

	overlapped := &syscall.Overlapped{}
	var flags uintptr
	if exclusive {
		flags = lockFileExclusive
	}

	result, _, callErr := lockFileExProc.Call(
		file.Fd(),
		flags,
		0,
		1,
		0,
		uintptr(unsafe.Pointer(overlapped)),
	)
	runtime.KeepAlive(overlapped)
	if result == 0 {
		return nil, windowsCallError(callErr)
	}

	return func() error {
		result, _, callErr := unlockFileExProc.Call(
			file.Fd(),
			0,
			1,
			0,
			uintptr(unsafe.Pointer(overlapped)),
		)
		runtime.KeepAlive(overlapped)
		if result == 0 {
			return windowsCallError(callErr)
		}
		return nil
	}, nil
}

func ensureLockByte(file *os.File) error {
	info, err := file.Stat()
	if err != nil {
		return err
	}
	if info.Size() > 0 {
		return nil
	}
	_, err = file.WriteAt([]byte{0}, 0)
	return err
}

func windowsCallError(err error) error {
	if err == syscall.Errno(0) {
		return syscall.EINVAL
	}
	return err
}
