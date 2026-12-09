package setting

import (
	"encoding/json"
	"os"
	"path/filepath"
)

const (
	appDir   = "hb"
	fileName = "setting.json"
)

type Setting map[string]string

func Path() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(configDir, appDir, fileName), nil
}

func Load() (values Setting, err error) {
	path, err := Path()
	if err != nil {
		return nil, err
	}
	lock, err := acquireFileLock(path, false)
	if err != nil {
		return nil, err
	}
	defer func() {
		if closeErr := lock.Close(); err == nil {
			err = closeErr
		}
	}()
	return load(path)
}

func Update(update func(Setting) error) (err error) {
	path, err := Path()
	if err != nil {
		return err
	}
	lock, err := acquireFileLock(path, true)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := lock.Close(); err == nil {
			err = closeErr
		}
	}()

	values, err := load(path)
	if err != nil {
		return err
	}
	if err := update(values); err != nil {
		return err
	}
	return save(path, values)
}

func Reset() (err error) {
	path, err := Path()
	if err != nil {
		return err
	}
	lock, err := acquireFileLock(path, true)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := lock.Close(); err == nil {
			err = closeErr
		}
	}()

	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func load(path string) (Setting, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return Setting{}, nil
	}
	if err != nil {
		return nil, err
	}

	values := Setting{}
	if err := json.Unmarshal(data, &values); err != nil {
		return nil, err
	}
	if values == nil {
		values = Setting{}
	}
	return values, nil
}

func save(path string, values Setting) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(values, "", "  ")
	if err != nil {
		return err
	}

	temp, err := os.CreateTemp(filepath.Dir(path), "."+fileName+".tmp-*")
	if err != nil {
		return err
	}
	tempPath := temp.Name()
	defer os.Remove(tempPath)
	defer temp.Close()

	if _, err := temp.Write(append(data, '\n')); err != nil {
		return err
	}
	if err := temp.Chmod(0o644); err != nil {
		return err
	}
	if err := temp.Sync(); err != nil {
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	return os.Rename(tempPath, path)
}
