package setting

import (
	"os"
	"path/filepath"
)

const lockSuffix = ".lock"

type fileLock struct {
	file    *os.File
	release func() error
}

func acquireFileLock(path string, exclusive bool) (*fileLock, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}

	file, err := os.OpenFile(path+lockSuffix, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}

	release, err := newPlatformLock(file, exclusive)
	if err != nil {
		file.Close()
		return nil, err
	}
	return &fileLock{file: file, release: release}, nil
}

func (l *fileLock) Close() error {
	releaseErr := l.release()
	closeErr := l.file.Close()
	if releaseErr != nil {
		return releaseErr
	}
	return closeErr
}
