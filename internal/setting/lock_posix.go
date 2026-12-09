//go:build darwin || dragonfly || freebsd || linux || netbsd || openbsd

package setting

import (
	"os"
	"syscall"
)

func newPlatformLock(file *os.File, exclusive bool) (func() error, error) {
	operation := syscall.LOCK_SH
	if exclusive {
		operation = syscall.LOCK_EX
	}
	if err := flock(file, operation); err != nil {
		return nil, err
	}
	return func() error {
		return flock(file, syscall.LOCK_UN)
	}, nil
}

func flock(file *os.File, operation int) error {
	for {
		err := syscall.Flock(int(file.Fd()), operation)
		if err != syscall.EINTR {
			return err
		}
	}
}
