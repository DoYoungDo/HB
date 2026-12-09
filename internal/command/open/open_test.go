package open

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"hb/internal/environment"
	"hb/internal/setting"

	cmd "github.com/DoYoungDo/commander-go"
)

func TestNewRegistersCommand(t *testing.T) {
	hb := cmd.New("hb")
	executor := &fakeExecutor{output: []byte("HBuilderX\nHBuilderX-extension\n")}
	newOpen(hb, executor, func() (setting.Setting, error) {
		return setting.Setting{environment.KeyHXCLI: "/tmp/hx-cli"}, nil
	}, fakeResolver{path: "/tmp/hx-cli"}, os.Stat)

	path := filepath.Join(t.TempDir(), "main.go")
	if err := os.WriteFile(path, []byte("package main"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if err := hb.ParseStrict([]string{"open", path}); err != nil {
		t.Fatalf("hb open: %v", err)
	}
	if !reflect.DeepEqual(executor.runArgs, []string{"open", "file", "--file", path, "--host", "HBuilderX"}) {
		t.Fatalf("run args = %v", executor.runArgs)
	}
}

func TestBuildHBuilderXArgs(t *testing.T) {
	hosts := []string{"HBuilderX", "HBuilderX-extension"}
	tests := []struct {
		name      string
		path      string
		isDir     bool
		extension bool
		want      []string
	}{
		{name: "directory", path: "/tmp/project", isDir: true, want: []string{"project", "open", "--path", "/tmp/project", "--host", "HBuilderX"}},
		{name: "file extension", path: "/tmp/a.go", extension: true, want: []string{"open", "file", "--file", "/tmp/a.go", "--host", "HBuilderX-extension"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := buildHBuilderXArgs(tt.path, tt.isDir, hosts, tt.extension); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("args = %v, want %v", got, tt.want)
			}
		})
	}
}

type fakeExecutor struct {
	output  []byte
	runArgs []string
}

func (f *fakeExecutor) Output(string, ...string) ([]byte, error) {
	return f.output, nil
}

func (f *fakeExecutor) Run(_ string, args ...string) error {
	f.runArgs = args
	return nil
}

func (f *fakeExecutor) Start(string, ...string) error {
	return nil
}

type fakeResolver struct {
	path string
	err  error
}

func (f fakeResolver) Resolve(setting.Setting) (string, error) {
	return f.path, f.err
}
