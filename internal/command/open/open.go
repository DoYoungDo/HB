package open

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"hb/internal/environment"
	"hb/internal/hxruntime"
	"hb/internal/setting"

	cmd "github.com/DoYoungDo/commander-go"
)

type Open struct {
	command      *cmd.Command
	executor     executor
	resolver     cliResolver
	loadSettings func() (setting.Setting, error)
	stat         func(string) (os.FileInfo, error)
}

type cliResolver interface {
	Resolve(setting.Setting) (string, error)
}

func New(parent *cmd.Command) *Open {
	executor := systemExecutor{}
	resolver := hxruntime.NewResolver(executor, os.Stdin, os.Stdout)
	return newOpen(parent, executor, resolver, setting.Load, os.Stat)
}

func newOpen(parent *cmd.Command, executor executor, resolver cliResolver, loadSettings func() (setting.Setting, error), stat func(string) (os.FileInfo, error)) *Open {
	open := &Open{
		command:      parent.Command("open", "打开文件或目录"),
		executor:     executor,
		resolver:     resolver,
		loadSettings: loadSettings,
		stat:         stat,
	}
	open.command.
		Arguments("<path>", "文件或目录路径", nil).
		Options("-e, --extension", "使用 HBuilderX-extension host", false).
		ActionE(open.run)
	return open
}

func (o *Open) run(ctx *cmd.Context) error {
	path, err := filepath.Abs(ctx.Args()[0].ForceToString())
	if err != nil {
		return err
	}
	info, err := o.stat(path)
	if err != nil {
		return fmt.Errorf("读取路径失败 %s: %w", path, err)
	}
	if !info.IsDir() && !info.Mode().IsRegular() {
		return fmt.Errorf("路径不是文件或目录: %s", path)
	}

	values, err := o.loadSettings()
	if err != nil {
		return err
	}
	useHBuilderV, err := boolSetting(values, environment.KeyEnableHBuilderV)
	if err != nil {
		return err
	}
	if useHBuilderV {
		return o.runHBuilderV(path, values)
	}

	return o.runHBuilderX(path, info.IsDir(), extensionEnabled(ctx), values)
}

func (o *Open) runHBuilderX(path string, isDir, extension bool, values setting.Setting) error {
	cliPath, err := o.resolver.Resolve(values)
	if err != nil {
		return err
	}

	output, err := o.executor.Output(cliPath, "listhost")
	if err != nil {
		return fmt.Errorf("%s listhost 执行失败: %w\n%s", cliPath, err, strings.TrimSpace(string(output)))
	}
	hosts := parseHosts(output)
	if len(hosts) == 0 {
		return fmt.Errorf("%s listhost 未返回 HBuilderX host", cliPath)
	}

	args := buildHBuilderXArgs(path, isDir, hosts, extension)
	if err := o.executor.Run(cliPath, args...); err != nil {
		return fmt.Errorf("%s %s 执行失败: %w", cliPath, strings.Join(args, " "), err)
	}
	return nil
}

func (o *Open) runHBuilderV(path string, values setting.Setting) error {
	home := firstConfigured(values,
		environment.KeyHVAlphaHome,
		environment.KeyHVDevHome,
		environment.KeyHVHome,
	)
	if home == "" {
		return fmt.Errorf("ENABLE_HBUILDERV 已开启，但未配置 HBuilderV 安装目录")
	}
	executable, err := findHBuilderVExecutable(home, o.stat)
	if err != nil {
		return err
	}
	if err := o.executor.Start(executable, path); err != nil {
		return fmt.Errorf("%s %s 启动失败: %w", executable, path, err)
	}
	return nil
}

func extensionEnabled(ctx *cmd.Context) bool {
	value := ctx.Opt("extension")
	return value.IsBool() && value.ToBool()
}

func boolSetting(values setting.Setting, key string) (bool, error) {
	value := strings.TrimSpace(values[key])
	if value == "" {
		return false, nil
	}
	enabled, err := strconv.ParseBool(value)
	if err != nil {
		return false, fmt.Errorf("%s 必须是布尔值: %w", key, err)
	}
	return enabled, nil
}

func firstConfigured(values setting.Setting, keys ...string) string {
	for _, key := range keys {
		if value := strings.TrimSpace(values[key]); value != "" {
			return value
		}
	}
	return ""
}

func parseHosts(output []byte) []string {
	seen := map[string]bool{}
	var hosts []string
	for _, line := range strings.Split(string(output), "\n") {
		host := strings.TrimSpace(line)
		if host != "HBuilderX" && host != "HBuilderX-extension" {
			continue
		}
		if !seen[host] {
			seen[host] = true
			hosts = append(hosts, host)
		}
	}
	return hosts
}

func buildHBuilderXArgs(path string, isDir bool, hosts []string, extension bool) []string {
	args := []string{"project", "open", "--path", path}
	if !isDir {
		args = []string{"open", "file", "--file", path}
	}
	if len(hosts) > 1 {
		host := "HBuilderX"
		if extension {
			host = "HBuilderX-extension"
		}
		args = append(args, "--host", host)
	}
	return args
}

func findHBuilderVExecutable(home string, stat func(string) (os.FileInfo, error)) (string, error) {
	names := []string{"HBuilderV", "HBuilderV-Dev", "HBuilderV-Alpha"}
	for _, name := range names {
		candidates := []string{
			filepath.Join(home, "Contents", "MacOS", name),
			filepath.Join(home, name+".exe"),
			filepath.Join(home, name),
		}
		for _, candidate := range candidates {
			info, err := stat(candidate)
			if err == nil && info.Mode().IsRegular() {
				return candidate, nil
			}
		}
	}
	return "", fmt.Errorf("未找到 HBuilderV 可执行文件: %s", home)
}
