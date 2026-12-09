package environment

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"hb/internal/setting"
)

func TestCheckInitializesMissingConfiguration(t *testing.T) {
	useTempConfigDir(t)

	hx := temporaryInstallation(t, KeyHXHome, KeyHXCLI, KeyHXVersion, "1.0.0")
	hv := temporaryInstallation(t, KeyHVHome, KeyHVCLI, KeyHVVersion, "2.0.0")
	var out bytes.Buffer
	err := check(strings.NewReader("y\n"), &out, func() []installation {
		return []installation{hx, hv}
	})
	if err != nil {
		t.Fatalf("check: %v", err)
	}

	values, err := setting.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	for key, want := range map[string]string{
		KeyHXHome:    hx.home,
		KeyHXCLI:     hx.cli,
		KeyHXVersion: hx.version,
		KeyHVHome:    hv.home,
		KeyHVCLI:     hv.cli,
		KeyHVVersion: hv.version,
	} {
		if values[key] != want {
			t.Errorf("%s = %q, want %q", key, values[key], want)
		}
	}

	path, err := setting.Path()
	if err != nil {
		t.Fatalf("Path: %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("configuration file was not created: %v", err)
	}
	if !strings.Contains(out.String(), "HBuilderX:") || !strings.Contains(out.String(), "是否将检测结果写入配置?") {
		t.Fatalf("unexpected output: %s", out.String())
	}
}

func TestCheckGuidesManualConfigurationWhenNothingDetected(t *testing.T) {
	useTempConfigDir(t)

	hx := temporaryInstallation(t, KeyHXHome, KeyHXCLI, KeyHXVersion, "1.0.0")
	hv := temporaryInstallation(t, KeyHVHome, KeyHVCLI, KeyHVVersion, "2.0.0")
	input := fmt.Sprintf(
		"y\n%s\n%s\n%s\n%s\n%s\n%s\ny\n",
		hx.home, hx.cli, hx.version,
		hv.home, hv.cli, hv.version,
	)
	var out bytes.Buffer
	if err := check(strings.NewReader(input), &out, func() []installation {
		return nil
	}); err != nil {
		t.Fatalf("check: %v", err)
	}

	values, err := setting.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if values[KeyHXHome] != hx.home || values[KeyHVHome] != hv.home {
		t.Fatalf("manual configuration was not saved: %v", values)
	}
	if !strings.Contains(out.String(), "未检测到完整运行环境，需要手动配置") {
		t.Fatalf("output does not offer manual configuration: %s", out.String())
	}
}

func TestCheckDoesNotWriteWhenInitialSetupIsDeclined(t *testing.T) {
	useTempConfigDir(t)

	hx := temporaryInstallation(t, KeyHXHome, KeyHXCLI, KeyHXVersion, "1.0.0")
	hv := temporaryInstallation(t, KeyHVHome, KeyHVCLI, KeyHVVersion, "2.0.0")
	var out bytes.Buffer
	if err := check(strings.NewReader("n\n"), &out, func() []installation {
		return []installation{hx, hv}
	}); err == nil {
		t.Fatal("check succeeded after user declined configuration")
	}

	path, err := setting.Path()
	if err != nil {
		t.Fatalf("Path: %v", err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("configuration file should not exist: %v", err)
	}
}

func TestCheckDoesNotDetectWhenEveryStartupCheckIsDisabled(t *testing.T) {
	useTempConfigDir(t)

	hx := temporaryInstallation(t, KeyHXHome, KeyHXCLI, KeyHXVersion, "1.0.0")
	hv := temporaryInstallation(t, KeyHVHome, KeyHVCLI, KeyHVVersion, "2.0.0")
	saveInstallations(t, []installation{hx, hv}, "false")

	var out bytes.Buffer
	called := false
	if err := check(strings.NewReader(""), &out, func() []installation {
		called = true
		return nil
	}); err != nil {
		t.Fatalf("check: %v", err)
	}
	if called {
		t.Fatal("detection ran while ENV_CHECK_ON_STARTUP=false")
	}
}

func TestCheckPromptsToUpdateDetectedChanges(t *testing.T) {
	useTempConfigDir(t)

	oldHX := temporaryInstallation(t, KeyHXHome, KeyHXCLI, KeyHXVersion, "1.0.0")
	oldHV := temporaryInstallation(t, KeyHVHome, KeyHVCLI, KeyHVVersion, "2.0.0")
	saveInstallations(t, []installation{oldHX, oldHV}, "true")

	newHX := temporaryInstallation(t, KeyHXHome, KeyHXCLI, KeyHXVersion, "1.1.0")
	newHV := temporaryInstallation(t, KeyHVHome, KeyHVCLI, KeyHVVersion, "2.1.0")
	var out bytes.Buffer
	if err := check(strings.NewReader("y\n"), &out, func() []installation {
		return []installation{newHX, newHV}
	}); err != nil {
		t.Fatalf("check: %v", err)
	}

	values, err := setting.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if values[KeyHXVersion] != "1.1.0" || values[KeyHVVersion] != "2.1.0" {
		t.Fatalf("detected updates were not saved: %v", values)
	}
	if !strings.Contains(out.String(), "检测到配置差异") || !strings.Contains(out.String(), "是否更新配置?") {
		t.Fatalf("unexpected output: %s", out.String())
	}
}

func TestDetectDarwinAt(t *testing.T) {
	root := t.TempDir()
	app := filepath.Join(root, "HBuilderX.app")
	writeTestFile(t, filepath.Join(app, "Contents", "MacOS", "cli"), "cli")
	writeTestFile(t, filepath.Join(app, "Contents", "HBuilderX", "plugins", "about", "package.json"), `{"version":"5.0.0"}`)

	got := detectDarwinAt([]string{root})
	if len(got) != 1 {
		t.Fatalf("detected %d installations, want 1", len(got))
	}
	if got[0].home != app || got[0].version != "5.0.0" {
		t.Fatalf("unexpected installation: %+v", got[0])
	}
}

func temporaryInstallation(t *testing.T, homeKey, cliKey, versionKey, version string) installation {
	t.Helper()
	home := t.TempDir()
	cli := filepath.Join(home, "cli")
	writeTestFile(t, cli, "cli")
	return installation{
		variant: variant{homeKey: homeKey, cliKey: cliKey, versionKey: versionKey, required: true},
		home:    home,
		cli:     cli,
		version: version,
	}
}

func saveInstallations(t *testing.T, installations []installation, checkEveryStartup string) {
	t.Helper()
	if err := setting.Update(func(values setting.Setting) error {
		applyInstallations(values, installations)
		values[KeyEnvCheckOnStartup] = checkEveryStartup
		return nil
	}); err != nil {
		t.Fatalf("save installations: %v", err)
	}
}

func useTempConfigDir(t *testing.T) {
	t.Helper()
	root := t.TempDir()
	t.Setenv("HOME", filepath.Join(root, "home"))
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(root, "config"))
	t.Setenv("APPDATA", filepath.Join(root, "appdata"))
}

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
}
