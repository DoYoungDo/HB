package conf

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"hb/internal/setting"

	cmd "github.com/DoYoungDo/commander-go"
)

func TestNewRegistersCommands(t *testing.T) {
	root := t.TempDir()
	t.Setenv("HOME", filepath.Join(root, "home"))
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(root, "config"))
	t.Setenv("APPDATA", filepath.Join(root, "appdata"))

	hb := cmd.New("hb")
	New(hb)

	if err := hb.ParseStrict([]string{"conf", "set", "theme", "dark"}); err != nil {
		t.Fatalf("hb conf set: %v", err)
	}
	if err := hb.ParseStrict([]string{"conf", "set", "lang", "zh-CN"}); err != nil {
		t.Fatalf("hb conf set lang: %v", err)
	}

	path, err := setting.Path()
	if err != nil {
		t.Fatalf("setting.Path: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read setting file: %v", err)
	}
	var values map[string]string
	if err := json.Unmarshal(data, &values); err != nil {
		t.Fatalf("unmarshal setting file: %v", err)
	}
	if values["theme"] != "dark" {
		t.Fatalf("theme = %q, want dark", values["theme"])
	}

	if err := hb.ParseStrict([]string{"conf", "del", "theme", "missing"}); err != nil {
		t.Fatalf("hb conf del: %v", err)
	}
	values, err = setting.Load()
	if err != nil {
		t.Fatalf("load after delete: %v", err)
	}
	if _, ok := values["theme"]; ok {
		t.Fatalf("theme was not deleted: %v", values)
	}
	if values["lang"] != "zh-CN" {
		t.Fatalf("unrelated configuration was removed: %v", values)
	}

	if err := hb.ParseStrict([]string{"conf", "list"}); err != nil {
		t.Fatalf("hb conf list: %v", err)
	}
	if err := hb.ParseStrict([]string{"conf"}); err != nil {
		t.Fatalf("hb conf: %v", err)
	}
	if err := hb.ParseStrict([]string{"conf", "reset"}); err != nil {
		t.Fatalf("hb conf reset: %v", err)
	}

	values, err = setting.Load()
	if err != nil {
		t.Fatalf("load reset setting: %v", err)
	}
	if len(values) != 0 {
		t.Fatalf("values after reset = %v, want empty", values)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("setting file still exists after reset: %v", err)
	}
}
