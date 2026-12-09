package hxruntime

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"

	"hb/internal/environment"
	"hb/internal/setting"
)

type Runner interface {
	Output(name string, args ...string) ([]byte, error)
}

type Resolver struct {
	runner Runner
	reader *bufio.Reader
	stdout io.Writer
}

type candidate struct {
	label string
	path  string
}

func NewResolver(runner Runner, stdin io.Reader, stdout io.Writer) *Resolver {
	return &Resolver{
		runner: runner,
		reader: bufio.NewReader(stdin),
		stdout: stdout,
	}
}

func (r *Resolver) Resolve(values setting.Setting) (string, error) {
	candidates := configuredCandidates(values)
	if len(candidates) == 0 {
		return "", fmt.Errorf("没有可用的 HBuilderX CLI 配置")
	}

	var running []candidate
	for _, item := range candidates {
		if _, err := r.runner.Output(item.path, "status"); err == nil {
			running = append(running, item)
		}
	}
	if len(running) == 1 {
		return running[0].path, nil
	}
	if len(candidates) == 1 {
		return candidates[0].path, nil
	}

	if len(running) > 1 {
		fmt.Fprintln(r.stdout, "检测到多个 HBuilderX 运行环境，请选择要使用的版本：")
	} else {
		fmt.Fprintln(r.stdout, "未检测到正在运行的 HBuilderX，请选择要使用的版本：")
	}
	return r.choose(candidates)
}

func configuredCandidates(values setting.Setting) []candidate {
	definitions := []candidate{
		{label: "HBuilderX", path: values[environment.KeyHXCLI]},
		{label: "HBuilderX-Dev", path: values[environment.KeyHXDevCLI]},
		{label: "HBuilderX-Alpha", path: values[environment.KeyHXAlphaCLI]},
	}

	var candidates []candidate
	for _, item := range definitions {
		item.path = strings.TrimSpace(item.path)
		if item.path != "" {
			candidates = append(candidates, item)
		}
	}
	return candidates
}

func (r *Resolver) choose(candidates []candidate) (string, error) {
	for {
		for i, item := range candidates {
			fmt.Fprintf(r.stdout, "  %d. %s\n", i+1, item.label)
		}
		fmt.Fprintf(r.stdout, "请输入序号 [1]: ")

		answer, err := r.reader.ReadString('\n')
		if err != nil && len(answer) == 0 {
			return "", err
		}
		value := strings.TrimSpace(answer)
		index := 1
		if value != "" {
			index, err = strconv.Atoi(value)
			if err != nil || index < 1 || index > len(candidates) {
				fmt.Fprintln(r.stdout, "序号无效，请重新输入。")
				continue
			}
		}
		return candidates[index-1].path, nil
	}
}
