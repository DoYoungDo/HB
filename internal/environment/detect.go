package environment

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
)

type installSpec struct {
	variant     variant
	homeName    string
	cliPaths    []string
	versionPath string
}

type packageInfo struct {
	Version string `json:"version"`
}

var darwinSpecs = []installSpec{
	{variant: variants[0], homeName: "HBuilderX.app", cliPaths: []string{"Contents/MacOS/cli"}, versionPath: "Contents/HBuilderX/plugins/about/package.json"},
	{variant: variants[1], homeName: "HBuilderX-Dev.app", cliPaths: []string{"Contents/MacOS/cli"}, versionPath: "Contents/HBuilderX/plugins/about/package.json"},
	{variant: variants[2], homeName: "HBuilderX-Alpha.app", cliPaths: []string{"Contents/MacOS/cli"}, versionPath: "Contents/HBuilderX/plugins/about/package.json"},
	{variant: variants[3], homeName: "HBuilderV.app", cliPaths: []string{"Contents/Resources/app/bin/cli"}, versionPath: "Contents/Resources/app/package.json"},
	{variant: variants[4], homeName: "HBuilderV-Dev.app", cliPaths: []string{"Contents/Resources/app/bin/cli"}, versionPath: "Contents/Resources/app/package.json"},
	{variant: variants[5], homeName: "HBuilderV-Alpha.app", cliPaths: []string{"Contents/Resources/app/bin/cli"}, versionPath: "Contents/Resources/app/package.json"},
}

var windowsSpecs = []installSpec{
	{variant: variants[0], homeName: "HBuilderX", cliPaths: []string{"cli.exe"}, versionPath: "plugins/about/package.json"},
	{variant: variants[1], homeName: "HBuilderX-Dev", cliPaths: []string{"cli.exe"}, versionPath: "plugins/about/package.json"},
	{variant: variants[2], homeName: "HBuilderX-Alpha", cliPaths: []string{"cli.exe"}, versionPath: "plugins/about/package.json"},
	{variant: variants[3], homeName: "HBuilderV", cliPaths: []string{"bin/cli.cmd", "resources/app/bin/cli.cmd"}, versionPath: "resources/app/package.json"},
	{variant: variants[4], homeName: "HBuilderV-Dev", cliPaths: []string{"bin/cli.cmd", "resources/app/bin/cli.cmd"}, versionPath: "resources/app/package.json"},
	{variant: variants[5], homeName: "HBuilderV-Alpha", cliPaths: []string{"bin/cli.cmd", "resources/app/bin/cli.cmd"}, versionPath: "resources/app/package.json"},
}

var unixSpecs = []installSpec{
	{variant: variants[0], homeName: "HBuilderX", cliPaths: []string{"cli"}, versionPath: "plugins/about/package.json"},
	{variant: variants[1], homeName: "HBuilderX-Dev", cliPaths: []string{"cli"}, versionPath: "plugins/about/package.json"},
	{variant: variants[2], homeName: "HBuilderX-Alpha", cliPaths: []string{"cli"}, versionPath: "plugins/about/package.json"},
	{variant: variants[3], homeName: "HBuilderV", cliPaths: []string{"bin/cli", "resources/app/bin/cli"}, versionPath: "resources/app/package.json"},
	{variant: variants[4], homeName: "HBuilderV-Dev", cliPaths: []string{"bin/cli", "resources/app/bin/cli"}, versionPath: "resources/app/package.json"},
	{variant: variants[5], homeName: "HBuilderV-Alpha", cliPaths: []string{"bin/cli", "resources/app/bin/cli"}, versionPath: "resources/app/package.json"},
}

func detectInstallations() []installation {
	switch runtime.GOOS {
	case "darwin":
		return detectDarwinAt(darwinRoots())
	case "windows":
		return detectFromRoots(windowsRoots(), windowsSpecs)
	default:
		return detectFromRoots(unixRoots(), unixSpecs)
	}
}

func detectDarwinAt(roots []string) []installation {
	return detectFromRoots(roots, darwinSpecs)
}

func detectFromRoots(roots []string, specs []installSpec) []installation {
	var installations []installation
	for _, spec := range specs {
		for _, root := range roots {
			home := filepath.Join(root, spec.homeName)
			cli := firstFile(home, spec.cliPaths)
			if cli == "" {
				continue
			}
			installations = append(installations, installation{
				variant: spec.variant,
				home:    home,
				cli:     cli,
				version: packageVersion(filepath.Join(home, spec.versionPath)),
			})
			break
		}
	}
	return installations
}

func darwinRoots() []string {
	roots := []string{"/Applications"}
	if home, err := os.UserHomeDir(); err == nil {
		roots = append(roots, filepath.Join(home, "Applications"))
	}
	return roots
}

func windowsRoots() []string {
	return compactPaths(
		filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs"),
		os.Getenv("LOCALAPPDATA"),
		os.Getenv("ProgramFiles"),
		os.Getenv("ProgramFiles(x86)"),
		os.Getenv("USERPROFILE"),
	)
}

func unixRoots() []string {
	return compactPaths("/opt", os.Getenv("HOME"))
}

func compactPaths(paths ...string) []string {
	var compact []string
	for _, path := range paths {
		if path != "" {
			compact = append(compact, path)
		}
	}
	return compact
}

func firstFile(home string, paths []string) string {
	for _, path := range paths {
		candidate := filepath.Join(home, filepath.FromSlash(path))
		if isFile(candidate) {
			return candidate
		}
	}
	return ""
}

func packageVersion(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	var info packageInfo
	if err := json.Unmarshal(data, &info); err != nil {
		return ""
	}
	return info.Version
}
