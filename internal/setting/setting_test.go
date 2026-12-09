package setting

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
	"time"
)

func TestLoadMissingFileReturnsEmptySetting(t *testing.T) {
	values, err := load(filepath.Join(t.TempDir(), "setting.json"))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(values) != 0 {
		t.Fatalf("values = %v, want empty", values)
	}
}

func TestSaveAndLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), appDir, fileName)
	want := Setting{
		"theme": "dark",
		"mode":  "compact",
	}

	if err := save(path, want); err != nil {
		t.Fatalf("save: %v", err)
	}

	got, err := load(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestReset(t *testing.T) {
	root := t.TempDir()
	t.Setenv("HOME", filepath.Join(root, "home"))
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(root, "config"))
	t.Setenv("APPDATA", filepath.Join(root, "appdata"))

	if err := Update(func(values Setting) error {
		values["theme"] = "dark"
		return nil
	}); err != nil {
		t.Fatalf("update: %v", err)
	}
	if err := Reset(); err != nil {
		t.Fatalf("reset: %v", err)
	}

	path, err := Path()
	if err != nil {
		t.Fatalf("Path: %v", err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("setting file still exists after reset: %v", err)
	}
}

func TestConcurrentUpdatesAreNotLost(t *testing.T) {
	root := t.TempDir()
	t.Setenv("HOME", filepath.Join(root, "home"))
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(root, "config"))
	t.Setenv("APPDATA", filepath.Join(root, "appdata"))

	const updates = 32
	errs := make(chan error, updates)
	var wg sync.WaitGroup
	wg.Add(updates)

	for i := 0; i < updates; i++ {
		go func(i int) {
			defer wg.Done()
			key := fmt.Sprintf("key-%02d", i)
			errs <- Update(func(values Setting) error {
				values[key] = "value"
				return nil
			})
		}(i)
	}

	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("update: %v", err)
		}
	}

	values, err := Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(values) != updates {
		t.Fatalf("loaded %d values, want %d", len(values), updates)
	}
}

func TestSharedLocksCanCoexist(t *testing.T) {
	path := filepath.Join(t.TempDir(), appDir, fileName)
	first, err := acquireFileLock(path, false)
	if err != nil {
		t.Fatalf("first shared lock: %v", err)
	}
	defer first.Close()

	errs := make(chan error, 1)
	go func() {
		second, err := acquireFileLock(path, false)
		if err == nil {
			err = second.Close()
		}
		errs <- err
	}()

	select {
	case err := <-errs:
		if err != nil {
			t.Fatalf("second shared lock: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("second shared lock blocked")
	}
}
