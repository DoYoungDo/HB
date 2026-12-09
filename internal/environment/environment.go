package environment

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"hb/internal/setting"
)

const (
	KeyEnvCheckOnStartup = "ENV_CHECK_ON_STARTUP"
	KeyEnableHBuilderV   = "ENABLE_HBUILDERV"

	KeyHXHome    = "HX_HOME"
	KeyHXCLI     = "HX_CLI"
	KeyHXVersion = "HX_VERSION"

	KeyHXDevHome    = "HX_DEV_HOME"
	KeyHXDevCLI     = "HX_DEV_CLI"
	KeyHXDevVersion = "HX_DEV_VERSION"

	KeyHXAlphaHome    = "HX_ALPHA_HOME"
	KeyHXAlphaCLI     = "HX_ALPHA_CLI"
	KeyHXAlphaVersion = "HX_ALPHA_VERSION"

	KeyHVHome    = "HV_HOME"
	KeyHVCLI     = "HV_CLI"
	KeyHVVersion = "HV_VERSION"

	KeyHVDevHome    = "HV_DEV_HOME"
	KeyHVDevCLI     = "HV_DEV_CLI"
	KeyHVDevVersion = "HV_DEV_VERSION"

	KeyHVAlphaHome    = "HV_ALPHA_HOME"
	KeyHVAlphaCLI     = "HV_ALPHA_CLI"
	KeyHVAlphaVersion = "HV_ALPHA_VERSION"
)

type variant struct {
	label      string
	homeKey    string
	cliKey     string
	versionKey string
	required   bool
}

type installation struct {
	variant variant
	home    string
	cli     string
	version string
}

var variants = []variant{
	{label: "HBuilderX", homeKey: KeyHXHome, cliKey: KeyHXCLI, versionKey: KeyHXVersion, required: true},
	{label: "HBuilderX-Dev", homeKey: KeyHXDevHome, cliKey: KeyHXDevCLI, versionKey: KeyHXDevVersion},
	{label: "HBuilderX-Alpha", homeKey: KeyHXAlphaHome, cliKey: KeyHXAlphaCLI, versionKey: KeyHXAlphaVersion},
	{label: "HBuilderV", homeKey: KeyHVHome, cliKey: KeyHVCLI, versionKey: KeyHVVersion, required: true},
	{label: "HBuilderV-Dev", homeKey: KeyHVDevHome, cliKey: KeyHVDevCLI, versionKey: KeyHVDevVersion},
	{label: "HBuilderV-Alpha", homeKey: KeyHVAlphaHome, cliKey: KeyHVAlphaCLI, versionKey: KeyHVAlphaVersion},
}

type fieldChange struct {
	key      string
	current  string
	detected string
}

func Check(stdin io.Reader, stdout io.Writer) error {
	return check(stdin, stdout, detectInstallations)
}

func check(stdin io.Reader, stdout io.Writer, detect func() []installation) error {
	reader := bufio.NewReader(stdin)
	path, err := setting.Path()
	if err != nil {
		return err
	}

	exists, err := fileExists(path)
	if err != nil {
		return err
	}
	values, err := setting.Load()
	if err != nil {
		return err
	}

	checkEveryStartup, err := checkOnStartup(values)
	if err != nil {
		return err
	}
	problems := validate(values)
	needsSetup := !exists || missingRequiredValues(values) || len(problems) > 0
	if needsSetup || checkEveryStartup {
		detected := detect()
		showDetected(stdout, detected)

		if needsSetup {
			draft := cloneSetting(values)
			applyInstallations(draft, detected)

			missing := manualVariants(draft)
			manualConfigured := false
			if len(missing) > 0 {
				fmt.Fprintln(stdout, "未检测到完整运行环境，需要手动配置。")
				confirmed, err := confirm(reader, stdout, "是否进入手动配置? [Y/n] ")
				if err != nil {
					return err
				}
				if !confirmed {
					return fmt.Errorf("未完成运行环境配置，可运行 hb conf set 手动配置")
				}
				for _, item := range missing {
					if err := promptInstallation(reader, stdout, draft, item); err != nil {
						return err
					}
				}
				manualConfigured = true
			}

			confirmPrompt := "是否将检测结果写入配置? [Y/n] "
			if manualConfigured {
				showDraft(stdout, draft)
				confirmPrompt = "是否将上述配置写入配置? [Y/n] "
			}
			confirmed, err := confirm(reader, stdout, confirmPrompt)
			if err != nil {
				return err
			}
			if !confirmed {
				return fmt.Errorf("未确认写入运行环境配置")
			}
			if err := writeSetting(draft); err != nil {
				return err
			}
		} else {
			changes := detectChanges(values, detected)
			if len(changes) > 0 {
				showChanges(stdout, changes)
				confirmed, err := confirm(reader, stdout, "是否更新配置? [Y/n] ")
				if err != nil {
					return err
				}
				if confirmed {
					if err := updateDetected(detected); err != nil {
						return err
					}
				} else if len(problems) > 0 {
					return formatProblems(path, problems)
				}
			}
		}

		values, err = setting.Load()
		if err != nil {
			return err
		}
		problems = validate(values)
	}
	if len(problems) > 0 {
		return formatProblems(path, problems)
	}
	return nil
}

func checkOnStartup(values setting.Setting) (bool, error) {
	value := strings.TrimSpace(values[KeyEnvCheckOnStartup])
	if value == "" {
		return false, nil
	}
	enabled, err := strconv.ParseBool(value)
	if err != nil {
		return false, fmt.Errorf("%s 必须是布尔值: %w", KeyEnvCheckOnStartup, err)
	}
	return enabled, nil
}

func updateDetected(detected []installation) error {
	return setting.Update(func(values setting.Setting) error {
		applyInstallations(values, detected)
		defaultCheckSetting(values)
		return nil
	})
}

func writeSetting(source setting.Setting) error {
	return setting.Update(func(values setting.Setting) error {
		for _, item := range variants {
			for _, key := range []string{item.homeKey, item.cliKey, item.versionKey} {
				if value := strings.TrimSpace(source[key]); value != "" {
					values[key] = value
				}
			}
		}
		defaultCheckSetting(values)
		return nil
	})
}

func applyInstallations(values setting.Setting, detected []installation) {
	for _, item := range detected {
		if item.home != "" {
			values[item.variant.homeKey] = item.home
		}
		if item.cli != "" {
			values[item.variant.cliKey] = item.cli
		}
		if item.version != "" {
			values[item.variant.versionKey] = item.version
		}
	}
}

func defaultCheckSetting(values setting.Setting) {
	if strings.TrimSpace(values[KeyEnvCheckOnStartup]) == "" {
		values[KeyEnvCheckOnStartup] = "false"
	}
	if strings.TrimSpace(values[KeyEnableHBuilderV]) == "" {
		values[KeyEnableHBuilderV] = "false"
	}
}

func cloneSetting(source setting.Setting) setting.Setting {
	values := make(setting.Setting, len(source))
	for key, value := range source {
		values[key] = value
	}
	return values
}

func missingRequiredValues(values setting.Setting) bool {
	for _, item := range variants {
		if !item.required {
			continue
		}
		if strings.TrimSpace(values[item.homeKey]) == "" ||
			strings.TrimSpace(values[item.cliKey]) == "" ||
			strings.TrimSpace(values[item.versionKey]) == "" {
			return true
		}
	}
	return false
}

func manualVariants(values setting.Setting) []variant {
	var missing []variant
	for _, item := range variants {
		home := strings.TrimSpace(values[item.homeKey])
		cli := strings.TrimSpace(values[item.cliKey])
		version := strings.TrimSpace(values[item.versionKey])
		configured := home != "" || cli != "" || version != ""
		if !item.required && !configured {
			continue
		}
		if home == "" || cli == "" || version == "" || !isDir(home) || !isFile(cli) {
			missing = append(missing, item)
		}
	}
	return missing
}

func detectChanges(values setting.Setting, detected []installation) []fieldChange {
	var changes []fieldChange
	for _, item := range detected {
		for key, value := range map[string]string{
			item.variant.homeKey:    item.home,
			item.variant.cliKey:     item.cli,
			item.variant.versionKey: item.version,
		} {
			if value != "" && values[key] != value {
				changes = append(changes, fieldChange{
					key:      key,
					current:  values[key],
					detected: value,
				})
			}
		}
	}
	return changes
}

func showDetected(stdout io.Writer, detected []installation) {
	byHomeKey := make(map[string]installation, len(detected))
	for _, item := range detected {
		byHomeKey[item.variant.homeKey] = item
	}

	fmt.Fprintln(stdout, "检测到运行环境：")
	for _, item := range variants {
		installation, ok := byHomeKey[item.homeKey]
		if !ok {
			fmt.Fprintf(stdout, "%s: 未检测到\n", item.label)
			continue
		}
		fmt.Fprintf(stdout, "%s:\n", item.label)
		fmt.Fprintf(stdout, "  安装目录: %s\n", installation.home)
		fmt.Fprintf(stdout, "  CLI: %s\n", installation.cli)
		fmt.Fprintf(stdout, "  版本: %s\n", installation.version)
	}
}

func showChanges(stdout io.Writer, changes []fieldChange) {
	fmt.Fprintln(stdout, "检测到配置差异：")
	for _, change := range changes {
		fmt.Fprintf(stdout, "%s:\n", change.key)
		fmt.Fprintf(stdout, "  当前: %s\n", change.current)
		fmt.Fprintf(stdout, "  检测: %s\n", change.detected)
	}
}

func promptInstallation(reader *bufio.Reader, stdout io.Writer, values setting.Setting, item variant) error {
	fmt.Fprintf(stdout, "配置 %s:\n", item.label)
	home, err := promptValue(reader, stdout, "  安装目录", values[item.homeKey], isDir, "安装目录不存在，请重新输入。")
	if err != nil {
		return err
	}
	cli, err := promptValue(reader, stdout, "  CLI 路径", values[item.cliKey], isFile, "CLI 文件不存在，请重新输入。")
	if err != nil {
		return err
	}
	version, err := promptValue(reader, stdout, "  版本", values[item.versionKey], nil, "")
	if err != nil {
		return err
	}
	values[item.homeKey] = home
	values[item.cliKey] = cli
	values[item.versionKey] = version
	return nil
}

func promptValue(reader *bufio.Reader, stdout io.Writer, label, current string, valid func(string) bool, invalidMessage string) (string, error) {
	for {
		fmt.Fprint(stdout, label)
		if current != "" {
			fmt.Fprintf(stdout, " [%s]", current)
		}
		fmt.Fprint(stdout, ": ")

		answer, err := reader.ReadString('\n')
		if err != nil && len(answer) == 0 {
			return "", err
		}
		value := strings.TrimSpace(answer)
		if value == "" {
			value = current
		}
		if value == "" {
			fmt.Fprintln(stdout, "不能为空，请重新输入。")
			continue
		}
		if valid != nil && !valid(value) {
			fmt.Fprintln(stdout, invalidMessage)
			current = value
			continue
		}
		return value, nil
	}
}

func showDraft(stdout io.Writer, values setting.Setting) {
	fmt.Fprintln(stdout, "待写入运行环境配置：")
	for _, item := range variants {
		home := values[item.homeKey]
		cli := values[item.cliKey]
		version := values[item.versionKey]
		if !item.required && home == "" && cli == "" && version == "" {
			continue
		}
		fmt.Fprintf(stdout, "%s:\n", item.label)
		fmt.Fprintf(stdout, "  安装目录: %s\n", home)
		fmt.Fprintf(stdout, "  CLI: %s\n", cli)
		fmt.Fprintf(stdout, "  版本: %s\n", version)
	}
}

func confirm(reader *bufio.Reader, stdout io.Writer, prompt string) (bool, error) {
	for {
		fmt.Fprint(stdout, prompt)
		answer, err := reader.ReadString('\n')
		if err != nil && len(answer) == 0 {
			return false, err
		}
		switch strings.ToLower(strings.TrimSpace(answer)) {
		case "", "y", "yes":
			return true, nil
		case "n", "no":
			return false, nil
		default:
			fmt.Fprintln(stdout, "请输入 y 或 n。")
		}
	}
}

func formatProblems(path string, problems []string) error {
	return fmt.Errorf("运行环境配置不完整（%s）：\n- %s", path, strings.Join(problems, "\n- "))
}

func validate(values setting.Setting) []string {
	var problems []string
	for _, item := range variants {
		home := strings.TrimSpace(values[item.homeKey])
		cli := strings.TrimSpace(values[item.cliKey])
		version := strings.TrimSpace(values[item.versionKey])
		configured := home != "" || cli != "" || version != ""
		if !item.required && !configured {
			continue
		}

		if home == "" {
			problems = append(problems, item.homeKey+" 缺失")
		} else if !isDir(home) {
			problems = append(problems, fmt.Sprintf("%s 指向的安装目录不存在: %s", item.homeKey, home))
		}
		if cli == "" {
			problems = append(problems, item.cliKey+" 缺失")
		} else if !isFile(cli) {
			problems = append(problems, fmt.Sprintf("%s 指向的 CLI 文件不存在: %s", item.cliKey, cli))
		}
		if version == "" {
			problems = append(problems, item.versionKey+" 缺失")
		}
	}
	return problems
}

func fileExists(path string) (bool, error) {
	_, err := os.Stat(path)
	if os.IsNotExist(err) {
		return false, nil
	}
	return err == nil, err
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}
